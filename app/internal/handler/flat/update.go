package flat

import (
	"context"
	"errors"

	"github.com/timurzdev/mentorship-test-task/internal/entity"
	"github.com/timurzdev/mentorship-test-task/internal/generated"
	"github.com/timurzdev/mentorship-test-task/internal/service/converters"
)

func (h *Handler) UpdateFlat(ctx context.Context, request generated.PostFlatUpdateRequestObject) (generated.PostFlatUpdateResponseObject, error) {
	if request.Body == nil {
		return generated.PostFlatUpdate400Response{}, nil
	}
	flat := converters.FlatUpdateFromGen(generated.PostFlatUpdateJSONBody(*request.Body))
	if !flat.Status.IsValid() {
		return generated.PostFlatUpdate400Response{}, nil
	}

	res, err := h.usecase.Update(ctx, flat)
	if err != nil {
		h.logger.Error(ctx, err)

		if errors.Is(err, entity.ErrorFlatNotFound) || errors.Is(err, entity.ErrorUpdatingFlat) {
			return generated.PostFlatUpdate400Response{}, nil
		}

		return generated.PostFlatUpdate500JSONResponse{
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
	return generated.PostFlatUpdate200JSONResponse(genResp), nil
}
