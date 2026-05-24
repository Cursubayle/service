package entity

import "errors"

var (
	ErrorCreatingHouse     = errors.New("error creating house")
	ErrorUserAlreadyExists = errors.New("user already exists")
)
