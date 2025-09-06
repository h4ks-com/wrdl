package models

import "time"

type User struct {
	ID        uint      `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Language struct {
	ID        uint      `json:"id"`
	UserID    uint      `json:"user_id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Word struct {
	ID           uint          `json:"id"`
	UserID       uint          `json:"user_id"`
	LanguageID   uint          `json:"language_id"`
	Language     *Language     `json:"language,omitempty"`
	Word         string        `json:"word"`
	Definition   string        `json:"definition"`
	SearchCount  int           `json:"search_count"`
	Examples     []Example     `json:"examples,omitempty"`
	Translations []Translation `json:"translations,omitempty"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
}

type Example struct {
	ID        uint      `json:"id"`
	WordID    uint      `json:"word_id"`
	Sentence  string    `json:"sentence"`
	Context   string    `json:"context"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Translation struct {
	ID             uint      `json:"id"`
	WordID         uint      `json:"word_id"`
	TargetLanguage string    `json:"target_language"`
	Translation    string    `json:"translation"`
	Context        string    `json:"context"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type WordsResponse struct {
	Words []Word `json:"words"`
	Total int64  `json:"total"`
}

type LanguagesResponse struct {
	Languages []Language `json:"languages"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type CreateWordRequest struct {
	LanguageID uint   `json:"language_id"`
	Word       string `json:"word"`
	Definition string `json:"definition"`
}

type CreateLanguageRequest struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	IsActive *bool  `json:"is_active,omitempty"`
}
