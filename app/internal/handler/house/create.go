package house

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/timurzdev/mentorship-test-task/internal/deps"
	"github.com/timurzdev/mentorship-test-task/internal/entity"
	"github.com/timurzdev/mentorship-test-task/internal/generated"
	"github.com/timurzdev/mentorship-test-task/internal/service/converters"
	houseusecases "github.com/timurzdev/mentorship-test-task/internal/usecase/house"
)

type Handler struct {
	usecase       *houseusecases.Usecase
	logger        deps.Logger
	rolesProvider deps.RolesProvider
}

func NewHandler(
	usecase *houseusecases.Usecase,
	logger deps.Logger,
	rolesProvider deps.RolesProvider,
) *Handler {
	return &Handler{
		usecase:       usecase,
		logger:        logger,
		rolesProvider: rolesProvider,
	}
}

// CreateHouse обрабатывает создание дома с типизированными объектами
func (h *Handler) CreateHouse(ctx context.Context, request generated.PostHouseCreateRequestObject) (generated.PostHouseCreateResponseObject, error) {
	if request.Body == nil {
		return generated.PostHouseCreate400Response{}, nil
	}

	house := converters.HouseFromGen(generated.PostHouseCreateJSONBody(*request.Body))

	// Валидация
	if err := validator.New().Struct(house); err != nil {
		h.logger.Error(ctx, err)
		return generated.PostHouseCreate400Response{}, nil
	}

	res, err := h.usecase.Handle(ctx, house)
	if err != nil {
		h.logger.Error(ctx, err)

		// Все ошибки создания дома считаем ошибками валидации (400)
		// В реальном приложении мы бы проверяли уникальность адреса до попытки вставки
		if errors.Is(err, entity.ErrorCreatingHouse) {
			return generated.PostHouseCreate400Response{}, nil
		}

		// Для неожиданных ошибок возвращаем 500
		return generated.PostHouseCreate500JSONResponse{
			N5xxJSONResponse: generated.N5xxJSONResponse{
				Body: struct {
					Code      *int    `json:"code,omitempty"`
					Message   string  `json:"message"`
					RequestId *string `json:"request_id,omitempty"`
				}{
					Message: "Internal server error",
				},
			},
		}, nil
	}

	genResp := converters.HouseToGen(*res)
	h.logger.Info(ctx, fmt.Sprintf("house created with ID: %d", res.ID))

	return generated.PostHouseCreate200JSONResponse(genResp), nil
}

func (h *Handler) GetFlats(ctx context.Context, request generated.GetHouseIdRequestObject) (generated.GetHouseIdResponseObject, error) {
	role, err := h.rolesProvider.GetRole(ctx)
	if err != nil {
		h.logger.Error(ctx, err)
		return generated.GetHouseId500JSONResponse{
			N5xxJSONResponse: generated.N5xxJSONResponse{
				Body: struct {
					Code      *int    `json:"code,omitempty"`
					Message   string  `json:"message"`
					RequestId *string `json:"request_id,omitempty"`
				}{
					Message: "Internal server error",
				},
			},
		}, nil
	}

	flats, err := h.usecase.GetFlats(ctx, request.Id, role)
	if err != nil {
		h.logger.Error(ctx, err)
		return generated.GetHouseId500JSONResponse{
			N5xxJSONResponse: generated.N5xxJSONResponse{
				Body: struct {
					Code      *int    `json:"code,omitempty"`
					Message   string  `json:"message"`
					RequestId *string `json:"request_id,omitempty"`
				}{
					Message: "Internal server error",
				},
			},
		}, nil
	}

	genFlats := make([]generated.Flat, 0, len(flats))
	for _, f := range flats {
		genFlats = append(genFlats, converters.FlatToGen(f))
	}

	return generated.GetHouseId200JSONResponse{Flats: genFlats}, nil
}

func (h *Handler) Subscribe(ctx context.Context, request generated.PostHouseIdSubscribeRequestObject) (generated.PostHouseIdSubscribeResponseObject, error) {
	if request.Body == nil {
		return generated.PostHouseIdSubscribe400Response{}, nil
	}
	if err := validator.New().Var(string(request.Body.Email), "required,email"); err != nil {
		return generated.PostHouseIdSubscribe400Response{}, nil
	}
	err := h.usecase.Subscribe(ctx, request.Id, string(request.Body.Email))

	if err != nil {
		h.logger.Error(ctx, err)

		if errors.Is(err, entity.ErrorSubscriptionAlreadyExists) {
			return generated.PostHouseIdSubscribe400Response{}, nil
		}
		return generated.PostHouseIdSubscribe500JSONResponse{
			N5xxJSONResponse: generated.N5xxJSONResponse{
				Body: struct {
					Code      *int    `json:"code,omitempty"`
					Message   string  `json:"message"`
					RequestId *string `json:"request_id,omitempty"`
				}{
					Message: "Internal server error",
				},
			},
		}, nil
	}

	return generated.PostHouseIdSubscribe200Response{}, nil
}
