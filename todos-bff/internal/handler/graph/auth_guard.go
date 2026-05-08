package graph

import (
	"context"

	"github.com/nhoainam/training-project/todos-bff/internal/domain/entity"
	http_middleware "github.com/nhoainam/training-project/todos-bff/internal/middleware/http"
)

// MustGetUserID should only be used when the @isAuthenticated directive is applied to the field.
func MustGetUserID(ctx context.Context) entity.UserID {
	userID, ok := http_middleware.UserIDFromContext(ctx)
	if !ok {
		// This should not happen if the @isAuthenticated directive is correctly applied.
		panic("MustGetUserID called on unauthenticated request. Did you forget to apply @isAuthenticated?")
	}

	return entity.UserID(userID)
}
