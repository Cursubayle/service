package entity

import "time"

type Notification struct {
	ID        int
	Email     string
	Message   string
	CreatedAt time.Time
}
