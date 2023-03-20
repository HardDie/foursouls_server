package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/HardDie/godb/v2"
	"github.com/dimonrus/gosql"

	"github.com/HardDie/foursouls_server/internal/entity"
)

type IUser interface {
	GetByID(tx godb.Queryer, ctx context.Context, id int32) (*entity.User, error)
	Create(tx godb.Queryer, ctx context.Context, name string) (*entity.User, error)
}

type User struct {
}

func NewUser() *User {
	return &User{}
}

func (r *User) GetByID(tx godb.Queryer, ctx context.Context, id int32) (*entity.User, error) {
	user := &entity.User{
		ID: id,
	}

	q := gosql.NewSelect().From("users")
	q.Columns().Add("username", "created_at", "updated_at", "deleted_at")
	q.Where().AddExpression("id = ?", id)
	q.Where().AddExpression("deleted_at IS NULL")
	row := tx.QueryRowContext(ctx, q.String(), q.GetArguments()...)

	err := row.Scan(&user.Username, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return user, nil

}
func (r *User) Create(tx godb.Queryer, ctx context.Context, name string) (*entity.User, error) {
	user := &entity.User{
		Username: name,
	}

	q := gosql.NewInsert().Into("users")
	q.Columns().Add("username")
	q.Columns().Arg(name)
	q.Returning().Add("id", "created_at", "updated_at")
	row := tx.QueryRowContext(ctx, q.String(), q.GetArguments()...)

	err := row.Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}
