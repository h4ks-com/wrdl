package models

import (
	"testing"
	"time"
)

func TestUserModel(t *testing.T) {
	user := User{
		ID:        1,
		Email:     "test@example.com",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if user.ID != 1 {
		t.Errorf("Expected ID 1, got %d", user.ID)
	}

	if user.Email != "test@example.com" {
		t.Errorf("Expected email test@example.com, got %s", user.Email)
	}
}

func TestLanguageModel(t *testing.T) {
	lang := Language{
		ID:       1,
		UserID:   1,
		Code:     "en",
		Name:     "English",
		IsActive: true,
	}

	if lang.Code != "en" {
		t.Errorf("Expected code 'en', got '%s'", lang.Code)
	}

	if lang.Name != "English" {
		t.Errorf("Expected name 'English', got '%s'", lang.Name)
	}

	if !lang.IsActive {
		t.Error("Expected IsActive to be true")
	}
}

func TestWordModel(t *testing.T) {
	word := Word{
		ID:          1,
		UserID:      1,
		LanguageID:  1,
		Word:        "hello",
		Definition:  "a greeting",
		SearchCount: 5,
	}

	if word.Word != "hello" {
		t.Errorf("Expected word 'hello', got '%s'", word.Word)
	}

	if word.Definition != "a greeting" {
		t.Errorf("Expected definition 'a greeting', got '%s'", word.Definition)
	}

	if word.SearchCount != 5 {
		t.Errorf("Expected search count 5, got %d", word.SearchCount)
	}
}

func TestExampleModel(t *testing.T) {
	example := Example{
		ID:       1,
		WordID:   1,
		Sentence: "Hello, world!",
		Context:  "greeting",
	}

	if example.Sentence != "Hello, world!" {
		t.Errorf("Expected sentence 'Hello, world!', got '%s'", example.Sentence)
	}

	if example.Context != "greeting" {
		t.Errorf("Expected context 'greeting', got '%s'", example.Context)
	}
}

func TestTranslationModel(t *testing.T) {
	translation := Translation{
		ID:             1,
		WordID:         1,
		TargetLanguage: "es",
		Translation:    "hola",
		Context:        "informal greeting",
	}

	if translation.TargetLanguage != "es" {
		t.Errorf("Expected target language 'es', got '%s'", translation.TargetLanguage)
	}

	if translation.Translation != "hola" {
		t.Errorf("Expected translation 'hola', got '%s'", translation.Translation)
	}

	if translation.Context != "informal greeting" {
		t.Errorf("Expected context 'informal greeting', got '%s'", translation.Context)
	}
}
