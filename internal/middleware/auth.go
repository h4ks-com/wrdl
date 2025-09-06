package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/matheus/wrdl/internal/auth"
	"github.com/matheus/wrdl/internal/models"
	"gorm.io/gorm"
)

func AuthMiddleware(db *gorm.DB, jwtSecret string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Skip auth for login and register endpoints
			if r.URL.Path == "/auth/login" || r.URL.Path == "/auth/register" {
				next.ServeHTTP(w, r)
				return
			}

			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "Authorization header required", http.StatusUnauthorized)
				return
			}

			var userID uint

			if strings.HasPrefix(authHeader, "Bearer ") {
				// JWT token
				token := strings.TrimPrefix(authHeader, "Bearer ")
				claims, err := auth.ValidateJWT(token, jwtSecret)
				if err != nil {
					http.Error(w, "Invalid token", http.StatusUnauthorized)
					return
				}
				userID = claims.UserID
			} else if strings.HasPrefix(authHeader, "Token ") {
				// API token
				token := strings.TrimPrefix(authHeader, "Token ")
				var user models.User
				if err := db.Where("api_token = ?", token).First(&user).Error; err != nil {
					http.Error(w, "Invalid API token", http.StatusUnauthorized)
					return
				}
				userID = user.ID
			} else {
				http.Error(w, "Invalid authorization format", http.StatusUnauthorized)
				return
			}

			// Add user ID to context
			ctx := context.WithValue(r.Context(), "user_id", userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
