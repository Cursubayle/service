package entity

type Flat struct {
	ID      int     `validate:"required,min=1"`
	HouseID int     `validate:"required,min=1"`
	Price   float64 `validate:"required,min=0"`
	Rooms   int     `validate:"required,min=1"`
	Status  Status
}

//статус валидируется отдельной функцией внутри метода
