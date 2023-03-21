package server

import (
	"net/http"

	"github.com/gorilla/mux"

	"github.com/HardDie/foursouls_server/internal/dto"
	"github.com/HardDie/foursouls_server/internal/entity"
	"github.com/HardDie/foursouls_server/internal/errs"
	"github.com/HardDie/foursouls_server/internal/logger"
	"github.com/HardDie/foursouls_server/internal/service"
	"github.com/HardDie/foursouls_server/internal/utils"
)

type User struct {
	userService service.IUser
	authService service.IAuth
}

func NewUser(user service.IUser, auth service.IAuth) *User {
	return &User{
		userService: user,
		authService: auth,
	}
}
func (s *User) RegisterPrivateRouter(router *mux.Router, middleware ...mux.MiddlewareFunc) {
	userRouter := router.PathPrefix("").Subrouter()
	userRouter.HandleFunc("/{id:[0-9]+}", s.Get).Methods(http.MethodGet)
	userRouter.HandleFunc("/user", s.User).Methods(http.MethodGet)
	userRouter.HandleFunc("/logout", s.Logout).Methods(http.MethodPost)
	userRouter.Use(middleware...)
}

/*
 * Private
 */

// swagger:parameters UserGetRequest
type UserGetRequest struct {
	// In: path
	ID int32 `json:"id"`
}

// swagger:response UserGetResponse
type UserGetResponse struct {
	// In: body
	Body struct {
		Data *entity.User `json:"data"`
	}
}

// swagger:route GET /api/v1/user/{id} User UserGetRequest
//
// # Getting information about a user by ID
//
//	Responses:
//	  200: UserGetResponse
func (s *User) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	id, err := utils.GetInt32FromPath(r, "id")
	if err != nil {
		http.Error(w, "Bad id in path", http.StatusBadRequest)
		return
	}
	req := dto.UserGetRequest{
		ID: id,
	}

	err = GetValidator().Struct(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	user, err := s.userService.GetByID(ctx, id)
	if err != nil {
		errs.HttpError(w, err)
		return
	}

	err = utils.Response(w, user)
	if err != nil {
		logger.Error.Println("error write to socket:", err.Error())
	}
}

// swagger:parameters UserUserRequest
type UserUserRequest struct {
}

// swagger:response UserUserResponse
type UserUserResponse struct {
	// In: body
	Body struct {
		Data *entity.User `json:"data"`
	}
}

// swagger:route GET /api/v1/user/user User UserUserRequest
//
// # Getting information about the current user
//
//	Responses:
//	  200: UserUserResponse
func (s *User) User(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := utils.GetUserIDFromContext(ctx)

	user, err := s.userService.GetByID(ctx, userID)
	if err != nil {
		errs.HttpError(w, err)
		return
	}

	err = utils.Response(w, user)
	if err != nil {
		logger.Error.Println("error write to socket:", err.Error())
	}
}

// swagger:parameters UserLogoutRequest
type UserLogoutRequest struct {
}

// swagger:response UserLogoutResponse
type UserLogoutResponse struct {
}

// swagger:route POST /api/v1/user/logout User UserLogoutRequest
//
// # Close the current access token
//
//	Responses:
//	  200: UserLogoutResponse
func (s *User) Logout(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	accessToken := utils.GetAccessTokenFromContext(ctx)

	err := s.authService.Logout(ctx, accessToken.ID)
	if err != nil {
		errs.HttpError(w, err)
		return
	}
}
