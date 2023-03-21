package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/HardDie/godb/v2"
	"github.com/dimonrus/gosql"

	"github.com/HardDie/foursouls_server/internal/entity"
)

type IAccessToken interface {
	CreateOrUpdate(tx godb.Queryer, ctx context.Context, userID int32, tokenHash string) (*entity.AccessToken, error)
	GetByUserID(tx godb.Queryer, ctx context.Context, tokenHash string) (*entity.AccessToken, error)
	DeleteByID(tx godb.Queryer, ctx context.Context, id int32) error
}

type AccessToken struct {
}

func NewAccessToken() *AccessToken {
	return &AccessToken{}
}

func (r *AccessToken) CreateOrUpdate(tx godb.Queryer, ctx context.Context, userID int32, tokenHash string) (*entity.AccessToken, error) {
	accessToken := &entity.AccessToken{
		UserID:    userID,
		TokenHash: tokenHash,
	}

	q := gosql.NewInsert().Into("access_tokens")
	q.Columns().Add("user_id", "token_hash")
	q.Columns().Arg(userID, tokenHash)
	q.Conflict().Object("user_id").Action("UPDATE").Set().
		Add("token_hash = EXCLUDED.token_hash", "updated_at = now()", "deleted_at = NULL")
	q.Returning().Add("id", "created_at", "updated_at")
	row := tx.QueryRowContext(ctx, q.String(), q.GetArguments()...)

	err := row.Scan(&accessToken.ID, &accessToken.CreatedAt, &accessToken.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return accessToken, nil
}
func (r *AccessToken) GetByUserID(tx godb.Queryer, ctx context.Context, tokenHash string) (*entity.AccessToken, error) {
	accessToken := &entity.AccessToken{
		TokenHash: tokenHash,
	}

	q := gosql.NewSelect().From("access_tokens")
	q.Columns().Add("id", "user_id", "created_at", "updated_at")
	q.Where().AddExpression("token_hash = ?", tokenHash)
	q.Where().AddExpression("deleted_at IS NULL")
	row := tx.QueryRowContext(ctx, q.String(), q.GetArguments()...)

	err := row.Scan(&accessToken.ID, &accessToken.UserID, &accessToken.CreatedAt, &accessToken.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return accessToken, nil
}
func (r *AccessToken) DeleteByID(tx godb.Queryer, ctx context.Context, id int32) error {
	q := gosql.NewUpdate().Table("access_tokens")
	q.Set().Add("deleted_at = now()")
	q.Where().AddExpression("id = ?", id)
	q.Where().AddExpression("deleted_at IS NULL")
	q.Returning().Add("id")
	row := tx.QueryRowContext(ctx, q.String(), q.GetArguments()...)

	err := row.Scan(&id)
	if err != nil {
		return err
	}
	return nil
}
