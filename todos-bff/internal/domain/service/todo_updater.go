package service

import (
	"context"

	"github.com/nhoainam/training-project/todos-bff/internal/domain/gateway"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase/input"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase/output"
)

type TodoUpdater struct {
	todoServiceCommandsGateway gateway.TodoServiceCommandsGateway
}

func NewTodoUpdater(todoServiceCommandsGateway gateway.TodoServiceCommandsGateway) usecase.TodoUpdater {
	return &TodoUpdater{
		todoServiceCommandsGateway: todoServiceCommandsGateway,
	}
}

func (s *TodoUpdater) UpdateTodo(ctx context.Context, in *input.UpdateTodoInput) (*output.TodoOutput, error) {
	entityTodo, err := s.todoServiceCommandsGateway.UpdateTodo(ctx, in.UserID, in.ListID, in.TodoID, &gateway.UpdateTodoInput{
		Title:   in.Title,
		Content: in.Content,
		Status:  in.Status,
		DueDate: in.DueDate,
	})
	if err != nil {
		return nil, err
	}

	return &output.TodoOutput{Todo: entityTodo}, nil
}
