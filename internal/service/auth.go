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
	GenerateCookie(ctx context.Context, userID int32) (*entity.Session, error)
	ValidateCookie(ctx context.Context, session string) (*entity.Session, error)
	Logout(ctx context.Context, sessionID int32) error
}

type Auth struct {
	userRepository    repository.IUser
	sessionRepository repository.ISession

	cfg *config.Config
	db  *db.DB
}

func NewAuth(db *db.DB, cfg *config.Config, user repository.IUser, session repository.ISession) *Auth {
	return &Auth{
		db:                db,
		cfg:               cfg,
		userRepository:    user,
		sessionRepository: session,
	}
}

func (s *Auth) Logout(ctx context.Context, sessionID int32) error {
	err := s.sessionRepository.DeleteByID(s.db.DB, ctx, sessionID)
	if err != nil {
		logger.Error.Printf("error deleting session: %v", err.Error())
		return errs.InternalError
	}
	return nil
}
func (s *Auth) GenerateCookie(ctx context.Context, userID int32) (*entity.Session, error) {
	// Generate session key
	sessionKey, err := utils.GenerateSessionKey()
	if err != nil {
		logger.Error.Printf("error generate session key: %v", err)
		return nil, errs.InternalError
	}

	// Write session to DB
	resp, err := s.sessionRepository.CreateOrUpdate(s.db.DB, ctx, userID, utils.HashSha256(sessionKey))
	if err != nil {
		logger.Error.Printf("write session to DB: %v", err)
		return nil, errs.InternalError
	}
	resp.Session = sessionKey

	// Do not show session hash in response
	resp.SessionHash = ""
	return resp, nil
}
func (s *Auth) ValidateCookie(ctx context.Context, sessionToken string) (*entity.Session, error) {
	// Check if session exist
	sessionHash := utils.HashSha256(sessionToken)
	session, err := s.sessionRepository.GetByUserID(s.db.DB, ctx, sessionHash)
	if err != nil {
		logger.Error.Printf("error read session from db: %v", err.Error())
		return nil, errs.InternalError
	}
	if session == nil {
		return nil, errs.SessionInvalid.AddMessage("session not exist")
	}

	// Check if session is not expired
	if time.Now().Sub(session.UpdatedAt) > time.Hour*24 {
		return nil, errs.SessionInvalid.AddMessage("session has expired")
	}
	return session, nil
}
