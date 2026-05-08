package handler

import (
	"context"

	"github.com/nhoainam/training-project/todos/internal/apperrors"
	"github.com/nhoainam/training-project/todos/internal/domain/entity"
	"github.com/nhoainam/training-project/todos/internal/handler/mapper"
	"github.com/nhoainam/training-project/todos/internal/usecase/input"
	todov1 "github.com/nhoainam/training-project/todos/proto/todo/v1"
)

func (s *server) CreateTodo(ctx context.Context, req *todov1.CreateTodoRequest) (*todov1.CreateTodoResponse, error) {
	if req.Todo == nil {
		return nil, toGRPCError(apperrors.NewInvalidParameter("todo is required", nil))
	}

	// Step 1: Parse proto request -> domain types
	parent, err := entity.ParseTodoListResourceName(req.GetParent())
	if err != nil {
		return nil, toGRPCError(apperrors.NewInvalidParameter("invalid todo list resource name", err))
	}
	if err := ensureResourceUserMatch(ctx, parent.UserID); err != nil {
		return nil, toGRPCError(err)
	}

	// Step 2: Build usecase input DTO
	in := input.TodoCreator{
		ListID:    parent.TodoListID,
		CreatorID: parent.UserID,
		Title:     req.Todo.Title,
		Content:   req.Todo.Content,
		Status:    mapper.PbToStatus(req.Todo.Status),
	}
	if req.Todo.DueDate != nil {
		t := req.Todo.DueDate.AsTime()
		in.DueDate = &t
	}

	// Step 3: Validate input
	if err := s.validator.Struct(&in); err != nil {
		return nil, toGRPCError(apperrors.NewInvalidParameter("invalid request", err))
	}

	// Step 4: Call usecase
	out, err := s.todoCreator.Create(ctx, &in)
	if err != nil {
		return nil, toGRPCError(err)
	}

	// Step 5: Map domain -> proto response
	return &todov1.CreateTodoResponse{
		Todo: mapper.TodoToPb(out.Todo),
	}, nil
}
