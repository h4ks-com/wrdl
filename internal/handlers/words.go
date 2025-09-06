package handlers

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/matheus/wrdl/internal/models"
	"gorm.io/gorm"
)

type WordHandler struct {
	DB *gorm.DB
}

type CreateWordRequest struct {
	Body struct {
		LanguageID uint   `json:"language_id" validate:"required"`
		Word       string `json:"word" validate:"required" example:"hello"`
		Definition string `json:"definition" example:"A greeting"`
	}
}

type CreateWordResponse struct {
	Body models.Word `json:"word"`
}

type GetWordsRequest struct {
	Query struct {
		LanguageID *uint   `query:"language_id" example:"1"`
		Search     *string `query:"search" example:"hello"`
		Sort       *string `query:"sort" example:"search_count" enum:"created_at,updated_at,search_count,word"`
		Order      *string `query:"order" example:"desc" enum:"asc,desc"`
		Limit      *int    `query:"limit" example:"20" minimum:"1" maximum:"100"`
		Offset     *int    `query:"offset" example:"0" minimum:"0"`
	}
}

type GetWordsResponse struct {
	Body struct {
		Words []models.Word `json:"words"`
		Total int64         `json:"total"`
	}
}

type UpdateWordRequest struct {
	Path struct {
		ID uint `path:"id" example:"1"`
	}
	Body struct {
		Word       *string `json:"word" example:"hello"`
		Definition *string `json:"definition" example:"A greeting"`
	}
}

type UpdateWordResponse struct {
	Body models.Word `json:"word"`
}

type CreateExampleRequest struct {
	Path struct {
		WordID uint `path:"word_id" example:"1"`
	}
	Body struct {
		Sentence string `json:"sentence" validate:"required" example:"Hello, how are you?"`
		Context  string `json:"context" example:"Casual greeting"`
	}
}

type CreateExampleResponse struct {
	Body models.Example `json:"example"`
}

type CreateTranslationRequest struct {
	Path struct {
		WordID uint `path:"word_id" example:"1"`
	}
	Body struct {
		TargetLanguage string `json:"target_language" validate:"required" example:"es"`
		Translation    string `json:"translation" validate:"required" example:"hola"`
		Context        string `json:"context" example:"Spanish greeting"`
	}
}

type CreateTranslationResponse struct {
	Body models.Translation `json:"translation"`
}

func (h *WordHandler) CreateWord(ctx context.Context, input *CreateWordRequest) (*CreateWordResponse, error) {
	userID, err := GetUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	// Verify language belongs to user
	var language models.Language
	if err := h.DB.Where("id = ? AND user_id = ?", input.Body.LanguageID, userID).First(&language).Error; err != nil {
		return nil, huma.Error404NotFound("Language not found")
	}

	word := models.Word{
		UserID:     userID,
		LanguageID: input.Body.LanguageID,
		Word:       input.Body.Word,
		Definition: input.Body.Definition,
	}

	if err := h.DB.Create(&word).Error; err != nil {
		return nil, huma.Error500InternalServerError("Failed to create word")
	}

	// Load relations
	h.DB.Preload("Examples").Preload("Translations").First(&word, word.ID)

	return &CreateWordResponse{Body: word}, nil
}

func (h *WordHandler) GetWords(ctx context.Context, input *GetWordsRequest) (*GetWordsResponse, error) {
	userID, err := GetUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	query := h.DB.Where("user_id = ?", userID)

	if input.Query.LanguageID != nil {
		query = query.Where("language_id = ?", *input.Query.LanguageID)
	}

	if input.Query.Search != nil && *input.Query.Search != "" {
		search := "%" + *input.Query.Search + "%"
		query = query.Where("word LIKE ? OR definition LIKE ?", search, search)
	}

	// Count total
	var total int64
	query.Model(&models.Word{}).Count(&total)

	// Apply sorting
	sort := "created_at"
	if input.Query.Sort != nil {
		sort = *input.Query.Sort
	}
	order := "desc"
	if input.Query.Order != nil {
		order = *input.Query.Order
	}
	query = query.Order(sort + " " + order)

	// Apply pagination
	limit := 20
	if input.Query.Limit != nil {
		limit = *input.Query.Limit
	}
	offset := 0
	if input.Query.Offset != nil {
		offset = *input.Query.Offset
	}
	query = query.Limit(limit).Offset(offset)

	var words []models.Word
	if err := query.Preload("Examples").Preload("Translations").Preload("Language").Find(&words).Error; err != nil {
		return nil, huma.Error500InternalServerError("Failed to fetch words")
	}

	// Increment search count for searched words
	if input.Query.Search != nil && *input.Query.Search != "" {
		for _, word := range words {
			h.DB.Model(&word).Update("search_count", word.SearchCount+1)
		}
	}

	return &GetWordsResponse{
		Body: struct {
			Words []models.Word `json:"words"`
			Total int64         `json:"total"`
		}{
			Words: words,
			Total: total,
		},
	}, nil
}

func (h *WordHandler) UpdateWord(ctx context.Context, input *UpdateWordRequest) (*UpdateWordResponse, error) {
	userID, err := GetUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	var word models.Word
	if err := h.DB.Where("id = ? AND user_id = ?", input.Path.ID, userID).First(&word).Error; err != nil {
		return nil, huma.Error404NotFound("Word not found")
	}

	updates := make(map[string]interface{})
	if input.Body.Word != nil {
		updates["word"] = *input.Body.Word
	}
	if input.Body.Definition != nil {
		updates["definition"] = *input.Body.Definition
	}

	if err := h.DB.Model(&word).Updates(updates).Error; err != nil {
		return nil, huma.Error500InternalServerError("Failed to update word")
	}

	// Reload with relations
	h.DB.Preload("Examples").Preload("Translations").Preload("Language").First(&word, word.ID)

	return &UpdateWordResponse{Body: word}, nil
}

func (h *WordHandler) CreateExample(ctx context.Context, input *CreateExampleRequest) (*CreateExampleResponse, error) {
	userID, err := GetUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	// Verify word belongs to user
	var word models.Word
	if err := h.DB.Where("id = ? AND user_id = ?", input.Path.WordID, userID).First(&word).Error; err != nil {
		return nil, huma.Error404NotFound("Word not found")
	}

	example := models.Example{
		WordID:   input.Path.WordID,
		Sentence: input.Body.Sentence,
		Context:  input.Body.Context,
	}

	if err := h.DB.Create(&example).Error; err != nil {
		return nil, huma.Error500InternalServerError("Failed to create example")
	}

	return &CreateExampleResponse{Body: example}, nil
}

func (h *WordHandler) CreateTranslation(ctx context.Context, input *CreateTranslationRequest) (*CreateTranslationResponse, error) {
	userID, err := GetUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	// Verify word belongs to user
	var word models.Word
	if err := h.DB.Where("id = ? AND user_id = ?", input.Path.WordID, userID).First(&word).Error; err != nil {
		return nil, huma.Error404NotFound("Word not found")
	}

	translation := models.Translation{
		WordID:         input.Path.WordID,
		TargetLanguage: input.Body.TargetLanguage,
		Translation:    input.Body.Translation,
		Context:        input.Body.Context,
	}

	if err := h.DB.Create(&translation).Error; err != nil {
		return nil, huma.Error500InternalServerError("Failed to create translation")
	}

	return &CreateTranslationResponse{Body: translation}, nil
}

func (h *WordHandler) DeleteWord(ctx context.Context, input *struct {
	Path struct {
		ID uint `path:"id" example:"1"`
	}
}) (*struct{}, error) {
	userID, err := GetUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	var word models.Word
	if err := h.DB.Where("id = ? AND user_id = ?", input.Path.ID, userID).First(&word).Error; err != nil {
		return nil, huma.Error404NotFound("Word not found")
	}

	if err := h.DB.Delete(&word).Error; err != nil {
		return nil, huma.Error500InternalServerError("Failed to delete word")
	}

	return &struct{}{}, nil
}
