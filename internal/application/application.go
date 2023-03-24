package application

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gorilla/mux"

	"github.com/HardDie/foursouls_server/internal/config"
	"github.com/HardDie/foursouls_server/internal/db"
	"github.com/HardDie/foursouls_server/internal/middleware"
	"github.com/HardDie/foursouls_server/internal/migration"
	"github.com/HardDie/foursouls_server/internal/repository"
	"github.com/HardDie/foursouls_server/internal/repository/memory"
	"github.com/HardDie/foursouls_server/internal/server"
	"github.com/HardDie/foursouls_server/internal/service"
)

type Application struct {
	Cfg    *config.Config
	DB     *db.DB
	Router *mux.Router
}

func Get() (*Application, error) {
	app := &Application{
		Cfg:    config.Get(),
		Router: mux.NewRouter(),
	}

	// Init DB
	newDB, err := db.Get(app.Cfg.DB)
	if err != nil {
		return nil, err
	}
	app.DB = newDB

	// Init migrations
	err = migration.NewMigrate(app.DB).Up()
	if err != nil {
		return nil, err
	}

	// Prepare router
	apiRouter := app.Router.PathPrefix("/api").Subrouter()
	v1Router := apiRouter.PathPrefix("/v1").Subrouter()

	// Init repositories
	userRepository := repository.NewUser()
	loginUserRepository := repository.NewLoginUser()
	accessTokenRepository := repository.NewAccessToken()
	userInSessionRepository := memory.NewUserInSession()
	publicSessionsRepository := memory.NewPublicSession()

	// Init services
	authService := service.NewAuth(app.DB, app.Cfg, userRepository, accessTokenRepository)
	userService := service.NewUser(app.DB, userRepository)
	loginUserService := service.NewLoginUser(app.DB, loginUserRepository, userRepository)
	sessionsService := service.NewSessions(userInSessionRepository, publicSessionsRepository)

	// Init severs
	userServer := server.NewUser(userService, authService)
	loginUserServer := server.NewLoginUser(loginUserService, authService)
	sessionsServer := server.NewSessionsUser(sessionsService)

	// Middleware
	authMiddleware := middleware.NewAuthMiddleware(authService)

	// Register servers
	userRouter := v1Router.PathPrefix("/user").Subrouter()
	userServer.RegisterPrivateRouter(userRouter,
		authMiddleware.RequestMiddleware,
	)

	loginUserRouter := v1Router.PathPrefix("/login_user").Subrouter()
	loginUserServer.RegisterPublicRouter(loginUserRouter)

	sessionsRouter := v1Router.PathPrefix("/sessions").Subrouter()
	sessionsServer.RegisterPrivateRouter(sessionsRouter,
		authMiddleware.RequestMiddleware,
	)

	return app, nil
}

func (app *Application) Run() error {
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigs
		app.Stop()
		os.Exit(0)
	}()

	defer app.Stop()
	return http.ListenAndServe(app.Cfg.Port, app.Router)
}

func (app *Application) Stop() {
	app.DB.DB.Close()
	app.DB = nil
	log.Println("Done")
}
