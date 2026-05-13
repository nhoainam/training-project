package handler

import (
	"context"
	"errors"

	"github.com/go-playground/validator/v10"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/nhoainam/training-project/todos/internal/apperrors"
	"github.com/nhoainam/training-project/todos/internal/domain/entity"
	grpcinterceptor "github.com/nhoainam/training-project/todos/internal/handler/grpc/interceptor"
	"github.com/nhoainam/training-project/todos/internal/usecase"
	todov1 "github.com/nhoainam/training-project/todos/proto/todo/v1"
)

// todo_handler.go — gRPC server struct, constructor, and shared helpers.
// Each RPC method is implemented in its own file:
//   get_todo_handler.go, list_todos_handler.go, create_todo_handler.go,
//   update_todo_handler.go, delete_todo_handler.go

type server struct {
	todov1.UnimplementedTodosServiceServer
	todoGetter  usecase.TodoGetter
	todoUpdater usecase.TodoUpdater
	todoLister  usecase.TodoLister
	todoCreator usecase.TodoCreator
	todoDeleter usecase.TodoDeleter
	validator   *validator.Validate
}

func NewServer(
	todoGetter usecase.TodoGetter,
	todoUpdater usecase.TodoUpdater,
	todoLister usecase.TodoLister,
	todoCreator usecase.TodoCreator,
	todoDeleter usecase.TodoDeleter,
	validator *validator.Validate,
) todov1.TodosServiceServer {
	return &server{
		todoGetter:  todoGetter,
		todoUpdater: todoUpdater,
		todoLister:  todoLister,
		todoCreator: todoCreator,
		todoDeleter: todoDeleter,
		validator:   validator,
	}
}

// toGRPCError converts an AppError to a proper gRPC status error.
// Without this, gRPC returns codes.Unknown for all domain errors.
func toGRPCError(err error) error {
	var appErr *apperrors.AppError
	if errors.As(err, &appErr) {
		switch appErr.Code {
		case apperrors.ErrorCodeNotFound:
			return status.Error(codes.NotFound, appErr.Message)
		case apperrors.ErrorCodeInvalidParameter:
			return status.Error(codes.InvalidArgument, appErr.Message)
		case apperrors.ErrorCodeAuthZ:
			return status.Error(codes.PermissionDenied, appErr.Message)
		case apperrors.ErrorCodeAuthN:
			return status.Error(codes.Unauthenticated, appErr.Message)
		default:
			return status.Error(codes.Internal, appErr.Message)
		}
	}
	return status.Error(codes.Internal, err.Error())
}

func ensureResourceUserMatch(ctx context.Context, resourceUserID entity.UserID) error {
	authenticatedUserID, ok := grpcinterceptor.AuthenticatedUserIDFromContext(ctx)
	if !ok {
		return apperrors.NewAuthN("authentication required", nil)
	}

	if authenticatedUserID != resourceUserID {
		return apperrors.NewAuthZ(
			"forbidden resource access",
			nil,
			apperrors.WithMetadata("authenticated_user_id", authenticatedUserID.Int64()),
			apperrors.WithMetadata("resource_user_id", resourceUserID.Int64()),
		)
	}

	return nil
}
