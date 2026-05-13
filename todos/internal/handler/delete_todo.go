package handler

import (
	"context"

	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/nhoainam/training-project/todos/internal/apperrors"
	"github.com/nhoainam/training-project/todos/internal/domain/entity"
	"github.com/nhoainam/training-project/todos/internal/usecase/input"
	todov1 "github.com/nhoainam/training-project/todos/proto/todo/v1"
)

func (s *server) DeleteTodo(ctx context.Context, req *todov1.DeleteTodoRequest) (*emptypb.Empty, error) {
	// Step 1: Parse proto request -> domain types
	name, err := entity.ParseTodoResourceName(req.Name)
	if err != nil {
		return nil, toGRPCError(apperrors.NewInvalidParameter("invalid todo resource name", err))
	}
	if err := ensureResourceUserMatch(ctx, name.UserID); err != nil {
		return nil, toGRPCError(err)
	}

	// Step 2: Build usecase input DTO
	in := input.TodoDeleter{
		Name: *name,
	}

	// Step 3: Validate input
	if err := s.validator.Struct(&in); err != nil {
		return nil, toGRPCError(apperrors.NewInvalidParameter("invalid request", err))
	}

	// Step 4: Call usecase
	if err := s.todoDeleter.Delete(ctx, &in); err != nil {
		return nil, toGRPCError(err)
	}

	return &emptypb.Empty{}, nil
}
