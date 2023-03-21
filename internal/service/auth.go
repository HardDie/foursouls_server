package service

import (
	"context"
	"time"

	"github.com/HardDie/foursouls_server/internal/config"
	"github.com/HardDie/foursouls_server/internal/db"
	"github.com/HardDie/foursouls_server/internal/entity"
	"github.com/HardDie/foursouls_server/internal/errs"
	"github.com/HardDie/foursouls_server/internal/logger"
	"github.com/HardDie/foursouls_server/internal/repository"
	"github.com/HardDie/foursouls_server/internal/utils"
)

type IAuth interface {
	GenerateCookie(ctx context.Context, userID int32) (*entity.AccessToken, error)
	ValidateCookie(ctx context.Context, accessToken string) (*entity.AccessToken, error)
	Logout(ctx context.Context, accessTokenID int32) error
}

type Auth struct {
	userRepository        repository.IUser
	accessTokenRepository repository.IAccessToken

	cfg *config.Config
	db  *db.DB
}

func NewAuth(db *db.DB, cfg *config.Config, user repository.IUser, accessToken repository.IAccessToken) *Auth {
	return &Auth{
		db:                    db,
		cfg:                   cfg,
		userRepository:        user,
		accessTokenRepository: accessToken,
	}
}

func (s *Auth) Logout(ctx context.Context, accessTokenID int32) error {
	err := s.accessTokenRepository.DeleteByID(s.db.DB, ctx, accessTokenID)
	if err != nil {
		logger.Error.Printf("error deleting access token: %v", err.Error())
		return errs.InternalError
	}
	return nil
}
func (s *Auth) GenerateCookie(ctx context.Context, userID int32) (*entity.AccessToken, error) {
	// Generate access token
	accessToken, err := utils.GenerateAccessTokenKey()
	if err != nil {
		logger.Error.Printf("error generate access token: %v", err)
		return nil, errs.InternalError
	}

	// Write access token to DB
	resp, err := s.accessTokenRepository.CreateOrUpdate(s.db.DB, ctx, userID, utils.HashSha256(accessToken))
	if err != nil {
		logger.Error.Printf("write access token to DB: %v", err)
		return nil, errs.InternalError
	}
	resp.Token = accessToken

	// Do not show access token hash in response
	resp.TokenHash = ""
	return resp, nil
}
func (s *Auth) ValidateCookie(ctx context.Context, accessToken string) (*entity.AccessToken, error) {
	// Check if access token exist
	accessTokenHash := utils.HashSha256(accessToken)
	token, err := s.accessTokenRepository.GetByUserID(s.db.DB, ctx, accessTokenHash)
	if err != nil {
		logger.Error.Printf("error read access token from db: %v", err.Error())
		return nil, errs.InternalError
	}
	if token == nil {
		return nil, errs.AccessTokenInvalid.AddMessage("access token not exist")
	}

	// Check if access token is not expired
	if time.Now().Sub(token.UpdatedAt) > time.Hour*24 {
		return nil, errs.AccessTokenInvalid.AddMessage("access token has expired")
	}
	return token, nil
}
