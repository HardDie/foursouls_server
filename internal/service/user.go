package service

import (
	"context"

	"github.com/HardDie/foursouls_server/internal/db"
	"github.com/HardDie/foursouls_server/internal/entity"
	"github.com/HardDie/foursouls_server/internal/errs"
	"github.com/HardDie/foursouls_server/internal/logger"
	"github.com/HardDie/foursouls_server/internal/repository"
)

type IUser interface {
	GetByID(ctx context.Context, id int32) (*entity.User, error)
}

type User struct {
	userRepository repository.IUser

	db *db.DB
}

func NewUser(db *db.DB, repository repository.IUser) *User {
	return &User{
		db:             db,
		userRepository: repository,
	}
}

func (s *User) GetByID(ctx context.Context, id int32) (*entity.User, error) {
	user, err := s.userRepository.GetByID(s.db.DB, ctx, id)
	if err != nil {
		logger.Error.Printf("error get user: %v", err.Error())
		return nil, errs.InternalError
	}
	return user, nil
}
