package flat

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/timurzdev/mentorship-test-task/internal/deps"
	"github.com/timurzdev/mentorship-test-task/internal/entity"
	"github.com/timurzdev/mentorship-test-task/internal/generated"
	"github.com/timurzdev/mentorship-test-task/internal/service/converters"
	flatusecases "github.com/timurzdev/mentorship-test-task/internal/usecase/flat"
)

type Handler struct {
	usecase *flatusecases.Usecase // Здесь будут зависимости, например usecase для работы с квартирами
	logger  deps.Logger
}

func NewHandler(
	usecase *flatusecases.Usecase,
	logger deps.Logger,
) *Handler {
	return &Handler{
		usecase: usecase,
		logger:  logger,
	}
}

func (h *Handler) CreateFlat(ctx context.Context, request generated.PostFlatCreateRequestObject) (generated.PostFlatCreateResponseObject, error) {
	// Здесь будет логика обработки запроса на создание квартиры
	// Например, валидация данных, вызов usecase и формирование ответа

	if request.Body == nil {
		return generated.PostFlatCreate400Response{}, nil
	}

	flat := converters.FlatFromGen(generated.PostFlatCreateJSONBody(*request.Body))

	if err := validator.New().Struct(flat); err != nil {
		return generated.PostFlatCreate400Response{}, nil
	}

	res, err := h.usecase.Handle(ctx, flat)
	if err != nil {
		h.logger.Error(ctx, err)
		if errors.Is(err, entity.ErrorCreatingFlat) {
			return generated.PostFlatCreate400Response{}, nil
		}
		return generated.PostFlatCreate500JSONResponse{
			N5xxJSONResponse: generated.N5xxJSONResponse{
				Body: struct {
					Code      *int    `json:"code,omitempty"`
					Message   string  `json:"message"`
					RequestId *string `json:"request_id,omitempty"`
				}{
					Message: "Internal Server Error",
				},
			},
		}, nil
	}
	genResp := converters.FlatToGen(*res)
	h.logger.Info(ctx, fmt.Sprintf("flat created with ID:%d", res.ID))

	return generated.PostFlatCreate200JSONResponse(genResp), nil
}
