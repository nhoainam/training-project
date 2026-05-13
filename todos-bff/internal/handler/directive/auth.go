package directive

import (
	"context"

	"github.com/99designs/gqlgen/graphql"

	"github.com/nhoainam/training-project/todos-bff/internal/apperrors"
	http_middleware "github.com/nhoainam/training-project/todos-bff/internal/middleware/http"
)

// Phase 3: @hasPermission directive implementation (authorization check on GraphQL fields). See resources/phase-03-graphql-bff.md
// File: todos-bff/internal/handler/graph/directives/

func IsAuthenticated() func(ctx context.Context, obj any, next graphql.Resolver) (any, error) {
	return func(ctx context.Context, obj any, next graphql.Resolver) (any, error) {
		_, ok := http_middleware.UserIDFromContext(ctx)
		if !ok {
			return nil, apperrors.NewAuthN("authentication required", nil)
		}
		return next(ctx)
	}
}

// func ValidateInput(v *validator.Validate) func(ctx context.Context, obj any, next graphql.Resolver) (any, error) {
// 	return func(ctx context.Context, obj any, next graphql.Resolver) (any, error) {
// 		// Validate input using go-playground/validator
// 		return next(ctx)
// 	}
// }
