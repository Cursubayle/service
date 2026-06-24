package repository

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/timurzdev/mentorship-test-task/internal/entity"
)

const (
	flatTable = "flat"
)

type flatRow struct {
	ID      int     `db:"id"`
	HouseID int     `db:"house_id"`
	Price   float64 `db:"price"`
	Rooms   int     `db:"rooms"`
	Status  string  `db:"status"`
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