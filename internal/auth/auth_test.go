package auth

import (
	"testing"
)

func TestHashPassword(t *testing.T) {
	password := "testpassword123"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}

	if hash == "" {
		t.Fatal("HashPassword returned empty hash")
	}

	if hash == password {
		t.Fatal("HashPassword returned the same as input password")
	}
}

func TestCheckPasswordHash(t *testing.T) {
	password := "testpassword123"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}

	// Test correct password
	if !CheckPasswordHash(password, hash) {
		t.Fatal("CheckPasswordHash failed for correct password")
	}

	// Test incorrect password
	if CheckPasswordHash("wrongpassword", hash) {
		t.Fatal("CheckPasswordHash succeeded for incorrect password")
	}
}

func TestGenerateJWT(t *testing.T) {
	userID := uint(123)
	email := "test@example.com"
	secret := "test-secret"

	token, err := GenerateJWT(userID, email, secret)
	if err != nil {
		t.Fatalf("GenerateJWT failed: %v", err)
	}

	if token == "" {
		t.Fatal("GenerateJWT returned empty token")
	}
}

func TestValidateJWT(t *testing.T) {
	userID := uint(123)
	email := "test@example.com"
	secret := "test-secret"

	token, err := GenerateJWT(userID, email, secret)
	if err != nil {
		t.Fatalf("GenerateJWT failed: %v", err)
	}

	// Test valid token
	claims, err := ValidateJWT(token, secret)
	if err != nil {
		t.Fatalf("ValidateJWT failed for valid token: %v", err)
	}

	if claims.UserID != userID {
		t.Errorf("Expected userID %d, got %d", userID, claims.UserID)
	}

	if claims.Email != email {
		t.Errorf("Expected email %s, got %s", email, claims.Email)
	}

	// Test invalid token
	_, err = ValidateJWT("invalid-token", secret)
	if err == nil {
		t.Fatal("ValidateJWT succeeded for invalid token")
	}

	// Test wrong secret
	_, err = ValidateJWT(token, "wrong-secret")
	if err == nil {
		t.Fatal("ValidateJWT succeeded for wrong secret")
	}
}

func TestGenerateAPIToken(t *testing.T) {
	token1, err := GenerateAPIToken()
	if err != nil {
		t.Fatalf("GenerateAPIToken failed: %v", err)
	}

	if token1 == "" {
		t.Fatal("GenerateAPIToken returned empty token")
	}

	if len(token1) != 64 { // 32 bytes = 64 hex characters
		t.Errorf("Expected token length 64, got %d", len(token1))
	}

	// Test uniqueness
	token2, err := GenerateAPIToken()
	if err != nil {
		t.Fatalf("GenerateAPIToken failed on second call: %v", err)
	}

	if token1 == token2 {
		t.Fatal("GenerateAPIToken returned the same token twice")
	}
}
