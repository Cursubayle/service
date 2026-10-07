package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/timurzdev/mentorship-test-task/internal/entity"
)

const (
	flatTable = "flat"
)

type flatRow struct {
	ID      int           `db:"id"`
	HouseID int           `db:"house_id"`
	Price   int           `db:"price"`
	Rooms   int           `db:"rooms"`
	Status  entity.Status `db:"status"`
}

func (r *Repository) CreateFlat(ctx context.Context, flat entity.Flat) (*entity.Flat, error) {
	var res *entity.Flat
	var err, txErr error

	txErr = sqlxTransaction(ctx, r.conn, func(tx *sqlx.Tx) error {
		res, err = r.CreateFlatTx(ctx, flat, tx)
		return err
	})
	if txErr != nil {
		return nil, txErr
	}
	return res, err
}

func (r *Repository) CreateFlatTx(ctx context.Context, flat entity.Flat, tx *sqlx.Tx) (*entity.Flat, error) {
	insertMap := map[string]any{
		"house_id": flat.HouseID,
		"price":    flat.Price,
		"rooms":    flat.Rooms,
		"status":   flat.Status,
	}
	sqlStr, args, err := r.qb.
		Insert(flatTable).
		SetMap(insertMap).
		Suffix("RETURNING *").
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("error building insert query: %w", err)
	}

	var row flatRow
	err = tx.GetContext(ctx, &row, sqlStr, args...)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) {
			switch pqErr.Code {
			case "23503", "23514":
				return nil, errors.Join(entity.ErrorCreatingFlat, err)
			}
		}
		return nil, fmt.Errorf("error creating flat: %w", err)
	}

	_, err = tx.ExecContext(ctx, "UPDATE house SET updated_at = now() WHERE id = $1", flat.HouseID)
	if err != nil {
		return nil, fmt.Errorf("error updating house updated_at: %w", err)
	}
	result := &entity.Flat{
		ID:      row.ID,
		HouseID: row.HouseID,
		Price:   row.Price,
		Rooms:   row.Rooms,
		Status:  row.Status,
	}

	return result, nil

}

func (r *Repository) UpdateFlat(ctx context.Context, flat entity.Flat) (*entity.Flat, error) {
	if flat.Status == "" {
		return r.getFlatByID(ctx, flat.ID)
	}

	sqlStr, args, err := r.qb.
		Update(flatTable).
		Set("status", flat.Status).
		Where(sq.Eq{"id": flat.ID}).
		Suffix("RETURNING *").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("error building update query: %w", err)
	}

	var row flatRow
	err = r.conn.GetContext(ctx, &row, sqlStr, args...)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, entity.ErrorFlatNotFound
		}
		var pqErr *pq.Error
		if errors.As(err, &pqErr) {
			switch pqErr.Code {
			case "23514":
				return nil, errors.Join(entity.ErrorUpdatingFlat, err)
			}
		}
		return nil, fmt.Errorf("error updating flat: %w", err)
	}

	return &entity.Flat{
		ID:      row.ID,
		HouseID: row.HouseID,
		Price:   row.Price,
		Rooms:   row.Rooms,
		Status:  row.Status,
	}, nil
}

func (r *Repository) getFlatByID(ctx context.Context, id int) (*entity.Flat, error) {
	sqlStr, args, err := r.qb.
		Select("*").
		From(flatTable).
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("error building select query: %w", err)
	}

	var row flatRow
	err = r.conn.GetContext(ctx, &row, sqlStr, args...)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, entity.ErrorFlatNotFound
		}
		return nil, fmt.Errorf("error getting flat: %w", err)
	}

	return &entity.Flat{
		ID:      row.ID,
		HouseID: row.HouseID,
		Price:   row.Price,
		Rooms:   row.Rooms,
		Status:  row.Status,
	}, nil
}

func (r *Repository) GetFlatsByHouseID(ctx context.Context, houseID int, status *entity.Status) ([]entity.Flat, error) {
	query := r.qb.Select("*").From(flatTable).Where(sq.Eq{"house_id": houseID})
	if status != nil {
		query = query.Where(sq.Eq{"status": *status})
	}

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("error building select query: %w", err)
	}

	var rows []flatRow
	if err = r.conn.SelectContext(ctx, &rows, sqlStr, args...); err != nil {
		return nil, fmt.Errorf("error getting flats: %w", err)
	}

	flats := make([]entity.Flat, 0, len(rows))
	for _, row := range rows {
		flats = append(flats, entity.Flat{
			ID:      row.ID,
			HouseID: row.HouseID,
			Price:   row.Price,
			Rooms:   row.Rooms,
			Status:  row.Status,
		})
	}
	return flats, nil
}
