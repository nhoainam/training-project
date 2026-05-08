package service

import (
	"context"

	"github.com/nhoainam/training-project/todos-bff/internal/domain/gateway"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase/input"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase/output"
)

type TodoCreator struct {
	todoServiceCommandsGateway gateway.TodoServiceCommandsGateway
}

func NewTodoCreator(todoServiceCommandsGateway gateway.TodoServiceCommandsGateway) usecase.TodoCreator {
	return &TodoCreator{
		todoServiceCommandsGateway: todoServiceCommandsGateway,
	}
}

func (s *TodoCreator) Create(ctx context.Context, input *input.CreateTodoInput) (*output.CreateTodoOutput, error) {
	entityTodo, err := s.todoServiceCommandsGateway.CreateTodo(ctx, input.UserID, input.ListID, &gateway.CreateTodoInput{
		Title:   input.Title,
		Content: input.Content,
		Status:  input.Status,
		DueDate: input.DueDate,
	})
	if err != nil {
		return nil, err
	}

	return &output.CreateTodoOutput{
		Todo: entityTodo,
	}, nil
}
