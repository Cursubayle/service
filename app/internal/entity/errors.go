package entity

import "errors"

var (
	ErrorCreatingHouse             = errors.New("error creating house")
	ErrorUserAlreadyExists         = errors.New("user already exists")
	ErrorUserNotFound              = errors.New("user not found")
	ErrorCreatingFlat              = errors.New("error creating flat")
	ErrorUpdatingFlat              = errors.New("error updating flat")
	ErrorFlatNotFound              = errors.New("flat not found")
	ErrorSubscriptionAlreadyExists = errors.New("user already subscribed")
)
