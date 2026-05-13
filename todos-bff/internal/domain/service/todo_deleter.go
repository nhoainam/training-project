package service

import (
	"context"

	"github.com/nhoainam/training-project/todos-bff/internal/domain/gateway"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase/input"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase/output"
)

type TodoDeleter struct {
	todoServiceCommandsGateway gateway.TodoServiceCommandsGateway
}

func NewTodoDeleter(todoServiceCommandsGateway gateway.TodoServiceCommandsGateway) usecase.TodoDeleter {
	return &TodoDeleter{
		todoServiceCommandsGateway: todoServiceCommandsGateway,
	}
}

func (s *TodoDeleter) DeleteTodo(ctx context.Context, in *input.DeleteTodoInput) (*output.DeleteTodoOutput, error) {
	err := s.todoServiceCommandsGateway.DeleteTodo(ctx, in.UserID, in.ListID, in.TodoID)
	if err != nil {
		return nil, err
	}

	return &output.DeleteTodoOutput{}, nil
}
