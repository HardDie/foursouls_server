package middleware

import (
	"context"
	"errors"
	"net/http"

	"github.com/HardDie/foursouls_server/internal/errs"
	"github.com/HardDie/foursouls_server/internal/service"
	"github.com/HardDie/foursouls_server/internal/utils"
)

type AuthMiddleware struct {
	authService service.IAuth
}

func NewAuthMiddleware(authService service.IAuth) *AuthMiddleware {
	return &AuthMiddleware{
		authService: authService,
	}
}
func (m *AuthMiddleware) RequestMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bearer := utils.GetBearer(r)

		// If we got no access token
		if bearer == "" {
			http.Error(w, "Invalid access token", http.StatusBadRequest)
			return
		}

		// Validate if access token is active
		ctx := r.Context()
		accessToken, err := m.authService.ValidateCookie(ctx, bearer)
		if err != nil {
			if errors.Is(err, errs.AccessTokenInvalid) {
				http.Error(w, err.Error(), http.StatusUnauthorized)
			} else {
				http.Error(w, "Internal error", http.StatusInternalServerError)
			}
			return
		}

		ctx = context.WithValue(ctx, "userID", accessToken.UserID)
		ctx = context.WithValue(ctx, "access_token", accessToken)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
