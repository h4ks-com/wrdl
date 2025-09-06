package routes

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/matheus/wrdl/internal/handlers"
)

// RegisterRoutes registers all API routes - shared between main.go and OpenAPI extraction
func RegisterRoutes(api huma.API, authHandler *handlers.AuthHandler, wordHandler *handlers.WordHandler, langHandler *handlers.LanguageHandler) {
	// Public routes
	huma.Register(api, huma.Operation{
		OperationID: "register",
		Method:      http.MethodPost,
		Path:        "/auth/register",
		Summary:     "Register a new user",
		Tags:        []string{"auth"},
	}, authHandler.Register)

	huma.Register(api, huma.Operation{
		OperationID: "login",
		Method:      http.MethodPost,
		Path:        "/auth/login",
		Summary:     "Login user",
		Tags:        []string{"auth"},
	}, authHandler.Login)

	// Protected routes - languages
	huma.Register(api, huma.Operation{
		OperationID:   "createLanguage",
		Method:        http.MethodPost,
		Path:          "/languages",
		Summary:       "Create a new language",
		Tags:          []string{"languages"},
		DefaultStatus: http.StatusCreated,
	}, langHandler.CreateLanguage)

	huma.Register(api, huma.Operation{
		OperationID: "getLanguages",
		Method:      http.MethodGet,
		Path:        "/languages",
		Summary:     "Get user languages",
		Tags:        []string{"languages"},
	}, langHandler.GetLanguages)

	huma.Register(api, huma.Operation{
		OperationID: "updateLanguage",
		Method:      http.MethodPut,
		Path:        "/languages/{id}",
		Summary:     "Update language",
		Tags:        []string{"languages"},
	}, langHandler.UpdateLanguage)

	huma.Register(api, huma.Operation{
		OperationID: "deleteLanguage",
		Method:      http.MethodDelete,
		Path:        "/languages/{id}",
		Summary:     "Delete language",
		Tags:        []string{"languages"},
	}, langHandler.DeleteLanguage)

	// Protected routes - words
	huma.Register(api, huma.Operation{
		OperationID:   "createWord",
		Method:        http.MethodPost,
		Path:          "/words",
		Summary:       "Create a new word",
		Tags:          []string{"words"},
		DefaultStatus: http.StatusCreated,
	}, wordHandler.CreateWord)

	huma.Register(api, huma.Operation{
		OperationID: "getWords",
		Method:      http.MethodGet,
		Path:        "/words",
		Summary:     "Get words",
		Tags:        []string{"words"},
	}, wordHandler.GetWords)

	huma.Register(api, huma.Operation{
		OperationID: "updateWord",
		Method:      http.MethodPut,
		Path:        "/words/{id}",
		Summary:     "Update word",
		Tags:        []string{"words"},
	}, wordHandler.UpdateWord)

	huma.Register(api, huma.Operation{
		OperationID: "deleteWord",
		Method:      http.MethodDelete,
		Path:        "/words/{id}",
		Summary:     "Delete word",
		Tags:        []string{"words"},
	}, wordHandler.DeleteWord)

	// Protected routes - examples
	huma.Register(api, huma.Operation{
		OperationID:   "createExample",
		Method:        http.MethodPost,
		Path:          "/words/{word_id}/examples",
		Summary:       "Create example for word",
		Tags:          []string{"examples"},
		DefaultStatus: http.StatusCreated,
	}, wordHandler.CreateExample)

	// Protected routes - translations
	huma.Register(api, huma.Operation{
		OperationID:   "createTranslation",
		Method:        http.MethodPost,
		Path:          "/words/{word_id}/translations",
		Summary:       "Create translation for word",
		Tags:          []string{"translations"},
		DefaultStatus: http.StatusCreated,
	}, wordHandler.CreateTranslation)

	// Protected routes - API token
	huma.Register(api, huma.Operation{
		OperationID:   "generateAPIToken",
		Method:        http.MethodPost,
		Path:          "/auth/token",
		Summary:       "Generate API token",
		Tags:          []string{"auth"},
		DefaultStatus: http.StatusCreated,
	}, authHandler.GenerateAPIToken)
}
