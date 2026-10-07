package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/timurzdev/mentorship-test-task/internal/deps"
	"github.com/timurzdev/mentorship-test-task/internal/entity"
	"github.com/timurzdev/mentorship-test-task/internal/generated"
	"github.com/timurzdev/mentorship-test-task/internal/service/token"
	"golang.org/x/crypto/bcrypt"
)

type postRegister400JSONResponse struct {
	Message string `json:"message"`
}

func (r postRegister400JSONResponse) VisitPostRegisterResponse(w http.ResponseWriter) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	return json.NewEncoder(w).Encode(r)
}

type userRepository interface {
	CreateUser(ctx context.Context, user entity.User) (*entity.User, error)
	GetUserByID(ctx context.Context, id string) (*entity.User, error)
	GetUserByEmail(ctx context.Context, email string) (*entity.User, error)
}

type Handler struct {
	tokenService *token.TokenService
	logger       deps.Logger
	userRepo     userRepository
}

func NewHandler(tokenService *token.TokenService, logger deps.Logger, userRepo userRepository) *Handler {
	return &Handler{
		tokenService: tokenService,
		logger:       logger,
		userRepo:     userRepo,
	}
}

// GetDummyLogin генерирует токен для тестовой авторизации
func (h *Handler) GetDummyLogin(ctx context.Context, request generated.GetDummyLoginRequestObject) (generated.GetDummyLoginResponseObject, error) {
	// Преобразуем UserType из generated в entity.Role
	var role entity.Role
	switch request.Params.UserType {
	case generated.Client:
		role = entity.RoleClient
	case generated.Moderator:
		role = entity.RoleModerator
	default:
		return generated.GetDummyLogin500JSONResponse{
			N5xxJSONResponse: generated.N5xxJSONResponse{
				Body: struct {
					Code      *int    `json:"code,omitempty"`
					Message   string  `json:"message"`
					RequestId *string `json:"request_id,omitempty"`
				}{
					Message: "Invalid user type",
				},
			},
		}, nil
	}

	// Генерируем случайный user ID для dummy login
	userID := uuid.New().String()

	// Генерируем токен
	tokenString, err := h.tokenService.GenerateToken(userID, role)
	if err != nil {
		h.logger.Error(ctx, err)
		return generated.GetDummyLogin500JSONResponse{
			N5xxJSONResponse: generated.N5xxJSONResponse{
				Body: struct {
					Code      *int    `json:"code,omitempty"`
					Message   string  `json:"message"`
					RequestId *string `json:"request_id,omitempty"`
				}{
					Message: "Failed to generate token",
				},
			},
		}, nil
	}

	h.logger.Info(ctx, "dummy login successful", "user_id", userID, "user_type", role)

	return generated.GetDummyLogin200JSONResponse{
		Token: &tokenString,
	}, nil
}

func (h *Handler) PostRegister(ctx context.Context, request generated.PostRegisterRequestObject) (generated.PostRegisterResponseObject, error) {
	if request.Body == nil || request.Body.Email == nil || request.Body.Password == nil || request.Body.UserType == nil {
		return generated.PostRegister400Response{}, nil
	}
	if err := validator.New().Var(string(*request.Body.Email), "required,email"); err != nil {
		return generated.PostRegister400Response{}, nil
	}

	user := entity.User{
		ID:       uuid.New().String(),
		Email:    string(*request.Body.Email),
		Password: string(*request.Body.Password),
		Role:     entity.Role(*request.Body.UserType),
	}
	userID, err := uuid.Parse(user.ID)
	if err != nil {
		return generated.PostRegister400Response{}, nil
	}

	_, err = h.userRepo.CreateUser(ctx, user)
	if err != nil {
		h.logger.Error(ctx, err)
		if errors.Is(err, entity.ErrorUserAlreadyExists) {
			return postRegister400JSONResponse{Message: "user already exists"}, nil
		}
		return generated.PostRegister500JSONResponse{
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

	h.logger.Info(ctx, "user registered", "email", string(*request.Body.Email))

	return generated.PostRegister200JSONResponse{
		UserId: &userID,
	}, nil
}

func (h *Handler) PostLogin(ctx context.Context, request generated.PostLoginRequestObject) (generated.PostLoginResponseObject, error) {

	if request.Body == nil || request.Body.Password == nil || request.Body.Email == nil {
		return generated.PostLogin400Response{}, nil
	}

	user, err := h.userRepo.GetUserByEmail(ctx, string(*request.Body.Email))

	switch {
	case errors.Is(err, entity.ErrorUserNotFound):
		return generated.PostLogin404Response{}, nil
	case err != nil:
		h.logger.Error(ctx, err)
		return generated.PostLogin500JSONResponse{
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
	case bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(*request.Body.Password)) != nil:
		return generated.PostLogin400Response{}, nil
	}

	tokenString, err := h.tokenService.GenerateToken(user.ID, user.Role)
	if err != nil {
		return generated.PostLogin500JSONResponse{
			N5xxJSONResponse: generated.N5xxJSONResponse{
				Body: struct {
					Code      *int    `json:"code,omitempty"`
					Message   string  `json:"message"`
					RequestId *string `json:"request_id,omitempty"`
				}{
					Message: "Failed to generate token",
				},
			},
		}, nil
	}

	return generated.PostLogin200JSONResponse{Token: &tokenString}, nil
}
