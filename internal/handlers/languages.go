package handlers

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/matheus/wrdl/internal/models"
	"gorm.io/gorm"
)

type LanguageHandler struct {
	DB *gorm.DB
}

type CreateLanguageRequest struct {
	Body struct {
		Code     string `json:"code" validate:"required,max=10" example:"en"`
		Name     string `json:"name" validate:"required" example:"English"`
		IsActive *bool  `json:"is_active" example:"true"`
	}
}

type CreateLanguageResponse struct {
	Body models.Language `json:"language"`
}

type GetLanguagesResponse struct {
	Body struct {
		Languages []models.Language `json:"languages"`
	}
}

type UpdateLanguageRequest struct {
	Path struct {
		ID uint `path:"id" example:"1"`
	}
	Body struct {
		Code     *string `json:"code" example:"en"`
		Name     *string `json:"name" example:"English"`
		IsActive *bool   `json:"is_active" example:"true"`
	}
}

type UpdateLanguageResponse struct {
	Body models.Language `json:"language"`
}

func (h *LanguageHandler) CreateLanguage(ctx context.Context, input *CreateLanguageRequest) (*CreateLanguageResponse, error) {
	userID, err := GetUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	isActive := true
	if input.Body.IsActive != nil {
		isActive = *input.Body.IsActive
	}

	language := models.Language{
		UserID:   userID,
		Code:     input.Body.Code,
		Name:     input.Body.Name,
		IsActive: isActive,
	}

	if err := h.DB.Create(&language).Error; err != nil {
		return nil, huma.Error500InternalServerError("Failed to create language")
	}

	return &CreateLanguageResponse{Body: language}, nil
}

func (h *LanguageHandler) GetLanguages(ctx context.Context, input *struct{}) (*GetLanguagesResponse, error) {
	userID, err := GetUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	var languages []models.Language
	if err := h.DB.Where("user_id = ?", userID).Order("created_at desc").Find(&languages).Error; err != nil {
		return nil, huma.Error500InternalServerError("Failed to fetch languages")
	}

	return &GetLanguagesResponse{
		Body: struct {
			Languages []models.Language `json:"languages"`
		}{
			Languages: languages,
		},
	}, nil
}

func (h *LanguageHandler) UpdateLanguage(ctx context.Context, input *UpdateLanguageRequest) (*UpdateLanguageResponse, error) {
	userID, err := GetUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	var language models.Language
	if err := h.DB.Where("id = ? AND user_id = ?", input.Path.ID, userID).First(&language).Error; err != nil {
		return nil, huma.Error404NotFound("Language not found")
	}

	updates := make(map[string]interface{})
	if input.Body.Code != nil {
		updates["code"] = *input.Body.Code
	}
	if input.Body.Name != nil {
		updates["name"] = *input.Body.Name
	}
	if input.Body.IsActive != nil {
		updates["is_active"] = *input.Body.IsActive
	}

	if err := h.DB.Model(&language).Updates(updates).Error; err != nil {
		return nil, huma.Error500InternalServerError("Failed to update language")
	}

	return &UpdateLanguageResponse{Body: language}, nil
}

func (h *LanguageHandler) DeleteLanguage(ctx context.Context, input *struct {
	Path struct {
		ID uint `path:"id" example:"1"`
	}
}) (*struct{}, error) {
	userID, err := GetUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	var language models.Language
	if err := h.DB.Where("id = ? AND user_id = ?", input.Path.ID, userID).First(&language).Error; err != nil {
		return nil, huma.Error404NotFound("Language not found")
	}

	if err := h.DB.Delete(&language).Error; err != nil {
		return nil, huma.Error500InternalServerError("Failed to delete language")
	}

	return &struct{}{}, nil
}
