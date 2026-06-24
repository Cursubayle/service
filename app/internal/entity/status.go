package entity

type Status string

const (
	StatusCreated      Status = "created"
	StatusApproved     Status = "approved"
	StatusDeclined     Status = "declined"
	StatusOnModeration Status = "on moderation"
)

// IsValid проверяет валидность статуса
func (s Status) IsValid() bool {
	switch s {
	case StatusCreated, StatusApproved, StatusDeclined, StatusOnModeration:
		return true
	default:
		return false
	}
}
