package service

import (
	"context"

	"github.com/HardDie/foursouls_server/internal/db"
	"github.com/HardDie/foursouls_server/internal/dto"
	"github.com/HardDie/foursouls_server/internal/entity"
	"github.com/HardDie/foursouls_server/internal/errs"
	"github.com/HardDie/foursouls_server/internal/logger"
	"github.com/HardDie/foursouls_server/internal/repository"
	"github.com/HardDie/foursouls_server/internal/utils"
)

type ILoginUser interface {
	Register(ctx context.Context, req *dto.LoginUserRegisterRequestDTO) (*entity.User, error)
	Login(ctx context.Context, req *dto.LoginUserLoginRequestDTO) (*entity.User, error)
}

type LoginUser struct {
	loginUserRepository repository.ILoginUser
	userRepository      repository.IUser

	db *db.DB
}

func NewLoginUser(db *db.DB, loginUser repository.ILoginUser, user repository.IUser) *LoginUser {
	return &LoginUser{
		db:                  db,
		loginUserRepository: loginUser,
		userRepository:      user,
	}
}

func (s *LoginUser) Register(ctx context.Context, req *dto.LoginUserRegisterRequestDTO) (*entity.User, error) {
	tx, err := s.db.BeginTx(ctx)
	if err != nil {
		logger.Error.Printf("error starting transaction: %v", err.Error())
		return nil, errs.InternalError
	}
	defer func() { s.db.EndTx(tx, err) }()

	// Check if username is not busy
	loginUser, err := s.loginUserRepository.GetByUsername(tx, ctx, req.Username)
	if err != nil {
		logger.Error.Printf("error while trying get user: %v", err.Error())
		return nil, errs.InternalError
	}
	if loginUser != nil {
		return nil, errs.BadRequest.AddMessage("username already exist")
	}

	// Hashing password
	hashPassword, err := utils.HashBcrypt(req.Password)
	if err != nil {
		logger.Error.Printf("error hash bcrypt: %v", err.Error())
		return nil, errs.InternalError
	}

	// Create a user
	user, err := s.userRepository.Create(tx, ctx, req.DisplayName)
	if err != nil {
		logger.Error.Printf("error writing user into DB: %v", err.Error())
		return nil, errs.InternalError
	}

	// Create a login_user with password
	loginUser, err = s.loginUserRepository.Create(tx, ctx, req.Username, hashPassword, user.ID)
	if err != nil {
		logger.Error.Printf("error writing user into DB: %v", err.Error())
		return nil, errs.InternalError
	}

	return user, nil
}
func (s *LoginUser) Login(ctx context.Context, req *dto.LoginUserLoginRequestDTO) (*entity.User, error) {
	tx, err := s.db.BeginTx(ctx)
	if err != nil {
		logger.Error.Printf("error starting transaction: %v", err.Error())
		return nil, errs.InternalError
	}
	defer func() { s.db.EndTx(tx, err) }()

	// Check if such login_user exist
	loginUser, err := s.loginUserRepository.GetByUsername(tx, ctx, req.Username)
	if err != nil {
		logger.Error.Printf("error while trying get login_user: %v", err.Error())
		return nil, errs.InternalError
	}
	if loginUser == nil {
		return nil, errs.BadRequest.AddMessage("username or password is invalid")
	}

	// Check if password is correct
	if !utils.HashBcryptCompare(req.Password, loginUser.PasswordHash) {
		return nil, errs.BadRequest.AddMessage("username or password is invalid")
	}

	// Get user
	user, err := s.userRepository.GetByID(tx, ctx, loginUser.UserID)
	if err != nil {
		logger.Error.Printf("error while trying get user: %v", err.Error())
		return nil, errs.InternalError
	}
	return user, nil
}
