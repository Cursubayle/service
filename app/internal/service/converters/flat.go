package converters

import (
	"github.com/timurzdev/mentorship-test-task/internal/entity"
	"github.com/timurzdev/mentorship-test-task/internal/generated"
)

func FlatFromGen(genReq generated.PostFlatCreateJSONBody) entity.Flat {
	var rooms int
	if genReq.Rooms != nil {
		rooms = *genReq.Rooms
	}

	return entity.Flat{
		HouseID: genReq.HouseId,
		Price:   float64(genReq.Price),
		Rooms:   rooms,
		Status:  entity.StatusCreated,
	}
}

func FlatUpdateFromGen(genReq generated.PostFlatUpdateJSONBody) entity.Flat {
	flat := entity.Flat{
		ID: genReq.Id,
	}
	if genReq.Status != nil {
		flat.Status = entity.Status(*genReq.Status)
	}
	return flat
}

func FlatToGen(f entity.Flat) generated.Flat {
	return generated.Flat{
		Id:      f.ID,
		HouseId: f.HouseID,
		Price:   generated.Price(f.Price),
		Rooms:   f.Rooms,
		Status:  generated.Status(f.Status),
	}
}
