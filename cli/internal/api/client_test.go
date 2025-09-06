package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/matheus/wrdl/cli/internal/models"
)

func TestClient_NewClient(t *testing.T) {
	client := NewClient("http://test.com")

	if client.baseURL != "http://test.com" {
		t.Errorf("Expected baseURL 'http://test.com', got '%s'", client.baseURL)
	}

	if client.httpClient == nil {
		t.Error("Expected httpClient to be initialized")
	}
}

func TestClient_NewClientDefault(t *testing.T) {
	client := NewClient("")

	if client.baseURL != "http://localhost:8080" {
		t.Errorf("Expected default baseURL 'http://localhost:8080', got '%s'", client.baseURL)
	}
}

func TestClient_SetToken(t *testing.T) {
	client := NewClient("http://test.com")
	token := "test-token"

	client.SetToken(token)

	if client.token != token {
		t.Errorf("Expected token '%s', got '%s'", token, client.token)
	}
}

func TestClient_SetAPIToken(t *testing.T) {
	client := NewClient("http://test.com")
	token := "test-api-token"

	client.SetAPIToken(token)

	if client.apiToken != token {
		t.Errorf("Expected API token '%s', got '%s'", token, client.apiToken)
	}
}

func TestClient_Login(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/auth/login" {
			t.Errorf("Expected path '/auth/login', got '%s'", r.URL.Path)
		}

		if r.Method != "POST" {
			t.Errorf("Expected method POST, got %s", r.Method)
		}

		// Mock successful login response
		response := models.AuthResponse{
			Token: "jwt-token-123",
			User: models.User{
				ID:    1,
				Email: "test@example.com",
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewClient(server.URL)

	authResp, err := client.Login("test@example.com", "password123")
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}

	if authResp.Token != "jwt-token-123" {
		t.Errorf("Expected token 'jwt-token-123', got '%s'", authResp.Token)
	}

	if authResp.User.Email != "test@example.com" {
		t.Errorf("Expected email 'test@example.com', got '%s'", authResp.User.Email)
	}

	// Verify token was set
	if client.token != "jwt-token-123" {
		t.Errorf("Expected client token to be set to 'jwt-token-123', got '%s'", client.token)
	}
}

func TestClient_GetLanguages(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/languages" {
			t.Errorf("Expected path '/languages', got '%s'", r.URL.Path)
		}

		if r.Method != "GET" {
			t.Errorf("Expected method GET, got %s", r.Method)
		}

		// Mock languages response
		response := models.LanguagesResponse{
			Languages: []models.Language{
				{
					ID:       1,
					Code:     "en",
					Name:     "English",
					IsActive: true,
				},
				{
					ID:       2,
					Code:     "es",
					Name:     "Spanish",
					IsActive: false,
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewClient(server.URL)
	client.SetToken("test-token")

	languages, err := client.GetLanguages()
	if err != nil {
		t.Fatalf("GetLanguages failed: %v", err)
	}

	if len(languages) != 2 {
		t.Errorf("Expected 2 languages, got %d", len(languages))
	}

	if languages[0].Code != "en" {
		t.Errorf("Expected first language code 'en', got '%s'", languages[0].Code)
	}

	if languages[1].Code != "es" {
		t.Errorf("Expected second language code 'es', got '%s'", languages[1].Code)
	}
}

func TestClient_CreateLanguage(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/languages" {
			t.Errorf("Expected path '/languages', got '%s'", r.URL.Path)
		}

		if r.Method != "POST" {
			t.Errorf("Expected method POST, got %s", r.Method)
		}

		// Mock created language response
		response := models.Language{
			ID:       3,
			Code:     "fr",
			Name:     "French",
			IsActive: true,
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewClient(server.URL)
	client.SetToken("test-token")

	active := true
	req := models.CreateLanguageRequest{
		Code:     "fr",
		Name:     "French",
		IsActive: &active,
	}

	language, err := client.CreateLanguage(req)
	if err != nil {
		t.Fatalf("CreateLanguage failed: %v", err)
	}

	if language.Code != "fr" {
		t.Errorf("Expected language code 'fr', got '%s'", language.Code)
	}

	if language.Name != "French" {
		t.Errorf("Expected language name 'French', got '%s'", language.Name)
	}

	if language.ID != 3 {
		t.Errorf("Expected language ID 3, got %d", language.ID)
	}
}
