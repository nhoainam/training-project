package handler

import (
	"context"

	"github.com/nhoainam/training-project/todos/internal/apperrors"
	"github.com/nhoainam/training-project/todos/internal/domain/entity"
	"github.com/nhoainam/training-project/todos/internal/handler/mapper"
	"github.com/nhoainam/training-project/todos/internal/usecase/input"
	todov1 "github.com/nhoainam/training-project/todos/proto/todo/v1"
)

func (s *server) UpdateTodo(ctx context.Context, req *todov1.UpdateTodoRequest) (*todov1.UpdateTodoResponse, error) {
	if req.Todo == nil {
		return nil, toGRPCError(apperrors.NewInvalidParameter("todo is required", nil))
	}

	// Step 1: Parse resource name from the todo message
	name, err := entity.ParseTodoResourceName(req.Todo.Name)
	if err != nil {
		return nil, toGRPCError(apperrors.NewInvalidParameter("invalid todo resource name", err))
	}
	if err := ensureResourceUserMatch(ctx, name.UserID); err != nil {
		return nil, toGRPCError(err)
	}

	// Step 2: Build input DTO — walk the FieldMask and set only the requested pointer fields
	in := input.TodoUpdater{
		Name: *name,
	}

	paths := req.GetUpdateMask().GetPaths()

	if len(paths) == 0 {
		return nil, toGRPCError(apperrors.NewInvalidParameter("update_mask is explicitly required", nil))
	}

	// Wildcard "*" signals a full update of all mutable fields
	if len(paths) == 1 && paths[0] == "*" {
		paths = []string{"title", "content", "status", "due_date"}
	}

	for _, path := range paths {
		switch path {
		case "title":
			v := req.Todo.Title
			in.Title = &v
		case "content":
			v := req.Todo.Content
			in.Content = &v
		case "status":
			s := mapper.PbToStatus(req.Todo.Status)
			in.Status = &s
		case "due_date":
			if req.Todo.DueDate != nil {
				t := req.Todo.DueDate.AsTime()
				in.DueDate = &t
			}
		}
	}

	// Step 3: Validate input
	if err := s.validator.Struct(&in); err != nil {
		return nil, toGRPCError(apperrors.NewInvalidParameter("invalid request", err))
	}

	// Step 4: Call usecase
	out, err := s.todoUpdater.Update(ctx, &in)
	if err != nil {
		return nil, toGRPCError(err)
	}

	// Step 5: Map domain -> proto response
	return &todov1.UpdateTodoResponse{
		Todo: mapper.TodoToPb(out.Todo),
	}, nil
}
