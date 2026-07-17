package entity

type Flat struct {
	ID      int
	HouseID int
	Price   float64
	Rooms   int `validate:"required,min=1"`
	Status  Status
}
