package handler

import (
	"context"

	"github.com/nhoainam/training-project/todos/internal/apperrors"
	"github.com/nhoainam/training-project/todos/internal/domain/entity"
	"github.com/nhoainam/training-project/todos/internal/handler/mapper"
	"github.com/nhoainam/training-project/todos/internal/usecase/input"
	todov1 "github.com/nhoainam/training-project/todos/proto/todo/v1"
)

func (s *server) ListTodos(ctx context.Context, req *todov1.ListTodosRequest) (*todov1.ListTodosResponse, error) {
	// Step 1: Parse proto request -> domain types
	parent, err := entity.ParseTodoListResourceName(req.GetParent())
	if err != nil {
		return nil, toGRPCError(apperrors.NewInvalidParameter("invalid todo list resource name", err))
	}
	if err := ensureResourceUserMatch(ctx, parent.UserID); err != nil {
		return nil, toGRPCError(err)
	}

	var statusFilter *entity.TodoStatus
	if req.Status != nil {
		s := mapper.PbToStatus(req.GetStatus())
		statusFilter = &s
	}

	// Step 2: Build usecase input DTO
	in := input.TodoLister{
		Name: entity.TodoListResourceName{
			UserID:     parent.UserID,
			TodoListID: parent.TodoListID,
		},
		Status: statusFilter,
		Limit:  req.GetLimit(),
		Offset: req.GetOffset(),
	}

	// Step 3: Validate input
	if err := s.validator.Struct(&in); err != nil {
		return nil, toGRPCError(apperrors.NewInvalidParameter("invalid request", err))
	}

	// Step 4: Call usecase
	out, err := s.todoLister.List(ctx, &in)
	if err != nil {
		return nil, toGRPCError(err)
	}

	// Step 5: Map domain -> proto response
	todos := make([]*todov1.Todo, 0, len(out.Todos))
	for _, t := range out.Todos {
		todos = append(todos, mapper.TodoToPb(t))
	}

	return &todov1.ListTodosResponse{
		Todos:      todos,
		TotalCount: out.TotalCount,
		ListName:   out.ListName,
	}, nil
}
