package entity

type Flat struct {
	ID      int
	HouseID int     `validate:"required,min=1"`
	Price   int     `validate:"min=0"`
	Rooms   int     `validate:"required,min=1"`
	Status  Status
}

//статус валидируется отдельной функцией внутри метода
