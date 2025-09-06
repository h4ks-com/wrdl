package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `json:"id" gorm:"primarykey"`
	Email     string         `json:"email" gorm:"uniqueIndex;not null"`
	Password  string         `json:"-" gorm:"not null"`
	APIToken  string         `json:"api_token,omitempty" gorm:"unique"`
	Languages []Language     `json:"languages,omitempty" gorm:"foreignKey:UserID"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

type Language struct {
	ID        uint      `json:"id" gorm:"primarykey"`
	UserID    uint      `json:"user_id" gorm:"not null;index"`
	User      User      `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Code      string    `json:"code" gorm:"not null;size:10"` // e.g., "en", "es", "fr"
	Name      string    `json:"name" gorm:"not null"`         // e.g., "English", "Spanish", "French"
	IsActive  bool      `json:"is_active" gorm:"default:true"`
	Words     []Word    `json:"words,omitempty" gorm:"foreignKey:LanguageID"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Word struct {
	ID           uint           `json:"id" gorm:"primarykey"`
	UserID       uint           `json:"user_id" gorm:"not null;index"`
	User         User           `json:"user,omitempty" gorm:"foreignKey:UserID"`
	LanguageID   uint           `json:"language_id" gorm:"not null;index"`
	Language     Language       `json:"language,omitempty" gorm:"foreignKey:LanguageID"`
	Word         string         `json:"word" gorm:"not null;index"`
	Definition   string         `json:"definition"`
	SearchCount  int            `json:"search_count" gorm:"default:0"`
	Examples     []Example      `json:"examples,omitempty" gorm:"foreignKey:WordID"`
	Translations []Translation  `json:"translations,omitempty" gorm:"foreignKey:WordID"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

type Example struct {
	ID        uint           `json:"id" gorm:"primarykey"`
	WordID    uint           `json:"word_id" gorm:"not null;index"`
	Word      Word           `json:"word,omitempty" gorm:"foreignKey:WordID"`
	Sentence  string         `json:"sentence" gorm:"not null"`
	Context   string         `json:"context"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

type Translation struct {
	ID             uint           `json:"id" gorm:"primarykey"`
	WordID         uint           `json:"word_id" gorm:"not null;index"`
	Word           Word           `json:"word,omitempty" gorm:"foreignKey:WordID"`
	TargetLanguage string         `json:"target_language" gorm:"not null;size:10"` // e.g., "es", "fr", "de"
	Translation    string         `json:"translation" gorm:"not null"`
	Context        string         `json:"context"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`
}
