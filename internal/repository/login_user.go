package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/HardDie/godb/v2"
	"github.com/dimonrus/gosql"

	"github.com/HardDie/foursouls_server/internal/entity"
)

type ILoginUser interface {
	GetByUsername(tx godb.Queryer, ctx context.Context, username string) (*entity.LoginUser, error)
	Create(tx godb.Queryer, ctx context.Context, username, passwordHash string, userID int32) (*entity.LoginUser, error)
}

type LoginUser struct {
}

func NewLoginUser() *LoginUser {
	return &LoginUser{}
}

func (r *LoginUser) GetByUsername(tx godb.Queryer, ctx context.Context, username string) (*entity.LoginUser, error) {
	loginUser := &entity.LoginUser{
		Username: username,
	}

	q := gosql.NewSelect().From("login_users")
	q.Columns().Add("id", "user_id", "password_hash", "created_at", "updated_at", "deleted_at")
	q.Where().AddExpression("username = ?", username)
	q.Where().AddExpression("deleted_at IS NULL")
	row := tx.QueryRowContext(ctx, q.String(), q.GetArguments()...)

	err := row.Scan(&loginUser.ID, &loginUser.UserID, &loginUser.PasswordHash,
		&loginUser.CreatedAt, &loginUser.UpdatedAt, &loginUser.DeletedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return loginUser, nil
}
func (r *LoginUser) Create(tx godb.Queryer, ctx context.Context, username, passwordHash string, userID int32) (*entity.LoginUser, error) {
	loginUser := &entity.LoginUser{
		UserID:       userID,
		Username:     username,
		PasswordHash: passwordHash,
	}

	q := gosql.NewInsert().Into("login_users")
	q.Columns().Add("user_id", "username", "password_hash")
	q.Columns().Arg(userID, username, passwordHash)
	q.Returning().Add("id", "created_at", "updated_at")
	row := tx.QueryRowContext(ctx, q.String(), q.GetArguments()...)

	err := row.Scan(&loginUser.ID, &loginUser.CreatedAt, &loginUser.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return loginUser, nil
}
