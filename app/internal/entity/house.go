package entity

import "time"

type House struct {
	ID        int
	Address   string `validate:"required"`
	Year      int    `validate:"min=0"`
	Developer *string
	CreatedAt time.Time
	UpdatedAt time.Time
}
