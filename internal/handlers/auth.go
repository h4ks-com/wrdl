package handlers

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/matheus/wrdl/internal/auth"
	"github.com/matheus/wrdl/internal/models"
	"gorm.io/gorm"
)

type AuthHandler struct {
	DB        *gorm.DB
	JWTSecret string
}

type LoginRequest struct {
	Body struct {
		Email    string `json:"email" validate:"required,email" example:"user@example.com"`
		Password string `json:"password" validate:"required,min=6" example:"password123"`
	}
}

type LoginResponse struct {
	Body struct {
		Token string      `json:"token" example:"jwt.token.here"`
		User  models.User `json:"user"`
	}
}

type RegisterRequest struct {
	Body struct {
		Email    string `json:"email" validate:"required,email" example:"user@example.com"`
		Password string `json:"password" validate:"required,min=6" example:"password123"`
	}
}

type RegisterResponse struct {
	Body struct {
		Message string      `json:"message" example:"User registered successfully"`
		User    models.User `json:"user"`
	}
}

type GenerateTokenResponse struct {
	Body struct {
		APIToken string `json:"api_token" example:"abcd1234efgh5678"`
	}
}

func (h *AuthHandler) Register(ctx context.Context, input *RegisterRequest) (*RegisterResponse, error) {
	// Check if user already exists
	var existingUser models.User
	if err := h.DB.Where("email = ?", input.Body.Email).First(&existingUser).Error; err == nil {
		return nil, huma.Error400BadRequest("User already exists")
	}

	// Hash password
	hashedPassword, err := auth.HashPassword(input.Body.Password)
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to hash password")
	}

	// Create user
	user := models.User{
		Email:    input.Body.Email,
		Password: hashedPassword,
	}

	if err := h.DB.Create(&user).Error; err != nil {
		return nil, huma.Error500InternalServerError("Failed to create user")
	}

	return &RegisterResponse{
		Body: struct {
			Message string      `json:"message" example:"User registered successfully"`
			User    models.User `json:"user"`
		}{
			Message: "User registered successfully",
			User:    user,
		},
	}, nil
}

func (h *AuthHandler) Login(ctx context.Context, input *LoginRequest) (*LoginResponse, error) {
	var user models.User
	if err := h.DB.Where("email = ?", input.Body.Email).First(&user).Error; err != nil {
		return nil, huma.Error401Unauthorized("Invalid credentials")
	}

	if !auth.CheckPasswordHash(input.Body.Password, user.Password) {
		return nil, huma.Error401Unauthorized("Invalid credentials")
	}

	token, err := auth.GenerateJWT(user.ID, user.Email, h.JWTSecret)
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to generate token")
	}

	return &LoginResponse{
		Body: struct {
			Token string      `json:"token" example:"jwt.token.here"`
			User  models.User `json:"user"`
		}{
			Token: token,
			User:  user,
		},
	}, nil
}

func (h *AuthHandler) GenerateAPIToken(ctx context.Context, input *struct{}) (*GenerateTokenResponse, error) {
	userID, err := GetUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	apiToken, err := auth.GenerateAPIToken()
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to generate API token")
	}

	// Update user with API token
	if err := h.DB.Model(&models.User{}).Where("id = ?", userID).Update("api_token", apiToken).Error; err != nil {
		return nil, huma.Error500InternalServerError("Failed to save API token")
	}

	return &GenerateTokenResponse{
		Body: struct {
			APIToken string `json:"api_token" example:"abcd1234efgh5678"`
		}{
			APIToken: apiToken,
		},
	}, nil
}
