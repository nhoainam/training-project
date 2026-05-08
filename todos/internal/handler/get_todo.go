package handler

import (
	"context"

	"github.com/nhoainam/training-project/todos/internal/apperrors"
	"github.com/nhoainam/training-project/todos/internal/domain/entity"
	"github.com/nhoainam/training-project/todos/internal/handler/mapper"
	"github.com/nhoainam/training-project/todos/internal/usecase/input"
	todov1 "github.com/nhoainam/training-project/todos/proto/todo/v1"
)

func (s *server) GetTodo(ctx context.Context, req *todov1.GetTodoRequest) (*todov1.GetTodoResponse, error) {
	// Step 1: Parse proto request -> domain types
	name, err := entity.ParseTodoResourceName(req.Name)
	if err != nil {
		return nil, toGRPCError(apperrors.NewInvalidParameter("invalid todo resource name", err))
	}
	if err := ensureResourceUserMatch(ctx, name.UserID); err != nil {
		return nil, toGRPCError(err)
	}

	// Step 2: Build usecase input DTO
	in := input.TodoGetter{
		Name: *name,
	}

	// Step 3: Validate input
	if err := s.validator.Struct(&in); err != nil {
		return nil, toGRPCError(apperrors.NewInvalidParameter("invalid request", err))
	}

	// Step 4: Call usecase
	out, err := s.todoGetter.Get(ctx, &in)
	if err != nil {
		return nil, toGRPCError(err)
	}

	// Step 5: Map domain -> proto response
	return &todov1.GetTodoResponse{
		Todo: mapper.TodoToPb(out.Todo),
	}, nil
}
