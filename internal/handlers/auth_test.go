package handlers

import (
	"context"
	"testing"

	"github.com/matheus/wrdl/internal/auth"
	"github.com/matheus/wrdl/internal/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}

	err = db.AutoMigrate(&models.User{}, &models.Language{}, &models.Word{}, &models.Example{}, &models.Translation{})
	if err != nil {
		t.Fatalf("Failed to migrate database: %v", err)
	}

	return db
}

func TestAuthHandler_Register(t *testing.T) {
	db := setupTestDB(t)
	handler := &AuthHandler{
		DB:        db,
		JWTSecret: "test-secret",
	}

	// Test successful registration
	t.Run("successful registration", func(t *testing.T) {
		req := &RegisterRequest{
			Body: struct {
				Email    string `json:"email" validate:"required,email" example:"user@example.com"`
				Password string `json:"password" validate:"required,min=6" example:"password123"`
			}{
				Email:    "test@example.com",
				Password: "password123",
			},
		}

		resp, err := handler.Register(context.Background(), req)
		if err != nil {
			t.Fatalf("Register failed: %v", err)
		}

		if resp.Body.Message != "User registered successfully" {
			t.Errorf("Expected success message, got %s", resp.Body.Message)
		}

		if resp.Body.User.Email != "test@example.com" {
			t.Errorf("Expected email test@example.com, got %s", resp.Body.User.Email)
		}
	})

	// Test duplicate registration
	t.Run("duplicate registration", func(t *testing.T) {
		req := &RegisterRequest{
			Body: struct {
				Email    string `json:"email" validate:"required,email" example:"user@example.com"`
				Password string `json:"password" validate:"required,min=6" example:"password123"`
			}{
				Email:    "test@example.com", // Same email as above
				Password: "password123",
			},
		}

		_, err := handler.Register(context.Background(), req)
		if err == nil {
			t.Fatal("Expected error for duplicate registration")
		}
	})
}

func TestAuthHandler_Login(t *testing.T) {
	db := setupTestDB(t)
	handler := &AuthHandler{
		DB:        db,
		JWTSecret: "test-secret",
	}

	// First register a user
	hashedPassword, _ := auth.HashPassword("password123")
	user := models.User{
		Email:    "test@example.com",
		Password: hashedPassword,
	}
	db.Create(&user)

	// Test successful login
	t.Run("successful login", func(t *testing.T) {
		req := &LoginRequest{
			Body: struct {
				Email    string `json:"email" validate:"required,email" example:"user@example.com"`
				Password string `json:"password" validate:"required,min=6" example:"password123"`
			}{
				Email:    "test@example.com",
				Password: "password123",
			},
		}

		resp, err := handler.Login(context.Background(), req)
		if err != nil {
			t.Fatalf("Login failed: %v", err)
		}

		if resp.Body.Token == "" {
			t.Error("Expected token in response")
		}

		if resp.Body.User.Email != "test@example.com" {
			t.Errorf("Expected email test@example.com, got %s", resp.Body.User.Email)
		}
	})

	// Test invalid credentials
	t.Run("invalid credentials", func(t *testing.T) {
		req := &LoginRequest{
			Body: struct {
				Email    string `json:"email" validate:"required,email" example:"user@example.com"`
				Password string `json:"password" validate:"required,min=6" example:"password123"`
			}{
				Email:    "test@example.com",
				Password: "wrongpassword",
			},
		}

		_, err := handler.Login(context.Background(), req)
		if err == nil {
			t.Fatal("Expected error for invalid credentials")
		}
	})

	// Test non-existent user
	t.Run("non-existent user", func(t *testing.T) {
		req := &LoginRequest{
			Body: struct {
				Email    string `json:"email" validate:"required,email" example:"user@example.com"`
				Password string `json:"password" validate:"required,min=6" example:"password123"`
			}{
				Email:    "nonexistent@example.com",
				Password: "password123",
			},
		}

		_, err := handler.Login(context.Background(), req)
		if err == nil {
			t.Fatal("Expected error for non-existent user")
		}
	})
}

func TestAuthHandler_GenerateAPIToken(t *testing.T) {
	db := setupTestDB(t)
	handler := &AuthHandler{
		DB:        db,
		JWTSecret: "test-secret",
	}

	// Create a user
	user := models.User{
		Email:    "test@example.com",
		Password: "hashedpassword",
	}
	db.Create(&user)

	// Test API token generation
	ctx := context.WithValue(context.Background(), "user_id", user.ID)

	resp, err := handler.GenerateAPIToken(ctx, &struct{}{})
	if err != nil {
		t.Fatalf("GenerateAPIToken failed: %v", err)
	}

	if resp.Body.APIToken == "" {
		t.Error("Expected API token in response")
	}

	if len(resp.Body.APIToken) != 64 {
		t.Errorf("Expected API token length 64, got %d", len(resp.Body.APIToken))
	}

	// Verify token was saved to database
	var updatedUser models.User
	db.First(&updatedUser, user.ID)
	if updatedUser.APIToken != resp.Body.APIToken {
		t.Error("API token not saved to database")
	}
}
