package service

import (
	"context"

	"github.com/nhoainam/training-project/todos/internal/domain/entity"
	"github.com/nhoainam/training-project/todos/internal/domain/gateway"
	"github.com/nhoainam/training-project/todos/internal/usecase"
	"github.com/nhoainam/training-project/todos/internal/usecase/input"
	"github.com/nhoainam/training-project/todos/internal/usecase/output"
)

type todoCreator struct {
	todoCommandsGateway gateway.TodoCommandsGateway
	binder              gateway.Binder
}

// NewTodoCreator creates a new TodoCreator service.
func NewTodoCreator(c gateway.TodoCommandsGateway, b gateway.Binder) usecase.TodoCreator {
	return &todoCreator{
		todoCommandsGateway: c,
		binder:              b,
	}
}

func (s *todoCreator) Create(ctx context.Context, in *input.TodoCreator) (out *output.TodoCreator, err error) {
	ctx = s.binder.Bind(ctx)
	defer func() {
		if err != nil {
			_ = s.binder.Rollback(ctx)
		} else {
			_ = s.binder.Commit(ctx)
		}
	}()

	todo := &entity.Todo{
		ListID:    in.ListID,
		CreatorID: in.CreatorID,
		Title:     in.Title,
		Content:   in.Content,
		Status:    in.Status,
		DueDate:   in.DueDate,
	}

	created, err := s.todoCommandsGateway.Create(ctx, todo)
	if err != nil {
		return nil, err
	}

	return &output.TodoCreator{Todo: created}, nil
}
