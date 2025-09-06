package handlers

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
)

// GetUserIDFromContext extracts user ID from request context
func GetUserIDFromContext(ctx context.Context) (uint, error) {
	userID, ok := ctx.Value("user_id").(uint)
	if !ok {
		return 0, huma.Error401Unauthorized("User not authenticated")
	}
	return userID, nil
}
