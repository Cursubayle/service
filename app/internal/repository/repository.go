// В слое репозитория мы описываем работу с нашей базой данных
package repository

import (
	"context"
	"errors"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/timurzdev/mentorship-test-task/internal/entity"
)

type userRow struct {
	ID       string `db:"id"`
	Email    string `db:"email"`
	Password string `db:"password"`
	Role     string `db:"role"`
}

type Repository struct {
	conn *sqlx.DB
	qb   sq.StatementBuilderType
}

func NewRepository(conn *sqlx.DB) *Repository {
	return &Repository{
		conn: conn,
		// инициализируем querybuilder тут, чтобы каждый раз не писать PlaceholderFormat(sq.Dollar)
		qb: sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
	}
}

func (r *Repository) CreateUser(ctx context.Context, user entity.User) (*entity.User, error) {
	query, args, err := r.qb.
		Insert("users").
		SetMap(map[string]any{
			"id":       user.ID,
			"email":    user.Email,
			"password": user.Password,
			"role":     user.Role,
		}).
		Suffix("RETURNING *").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("error building query: %w", err)
	}

	var row userRow
	if err = r.conn.GetContext(ctx, &row, query, args...); err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) {
			switch pqErr.Code {
			case "23505": // такой айдишник уже существует
				fmt.Println("uje est")
				return nil, entity.ErrorUserAlreadyExists

			default:
				return nil, fmt.Errorf("database error: %w", err) //  остальные не придумал
			}
		}
		return nil, fmt.Errorf("error inserting user: %w", err)
	}

	return &entity.User{
		ID:       row.ID,
		Email:    row.Email,
		Password: row.Password,
		Role:     entity.Role(row.Role),
	}, nil
}

func (r *Repository) GetUserByID(ctx context.Context, id string) (*entity.User, error) {
	query, args, err := r.qb.Select("*").From("users").Where(sq.Eq{"id": id}).ToSql()
	if err != nil {
		return nil, fmt.Errorf("error building query: %w", err)
	}

	var row userRow
	if err = r.conn.GetContext(ctx, &row, query, args...); err != nil {
		return nil, fmt.Errorf("error getting user: %w", err)
	}

	return &entity.User{
		ID:       row.ID,
		Email:    row.Email,
		Password: row.Password,
		Role:     entity.Role(row.Role),
	}, nil

}
