package service

import (
	"context"

	"github.com/nhoainam/training-project/todos-bff/internal/domain/gateway"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase/input"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase/output"
)

type todoService struct {
	todoServiceQueriesGateway gateway.TodoServiceQueriesGateway
}

func NewTodoService(todoServiceQueriesGateway gateway.TodoServiceQueriesGateway) usecase.TodoGetter {
	return &todoService{
		todoServiceQueriesGateway: todoServiceQueriesGateway,
	}
}

func (s *todoService) GetTodo(ctx context.Context, in *input.GetTodoInput) (*output.TodoOutput, error) {
	entityTodo, err := s.todoServiceQueriesGateway.GetTodo(ctx, in.UserID, in.ListID, in.TodoID)
	if err != nil {
		return nil, err
	}

	return &output.TodoOutput{
		Todo: entityTodo,
	}, nil
}

func (s *todoService) ListTodos(ctx context.Context, in *input.ListTodosInput) (*output.TodoListOutput, error) {
	result, err := s.todoServiceQueriesGateway.ListTodos(ctx, in.UserID, in.ListID, &gateway.ListTodosOptions{
		Pagination: &gateway.OffsetPage{
			Limit:  in.Limit,
			Offset: in.Offset,
		},
	})
	if err != nil {
		return nil, err
	}

	return &output.TodoListOutput{
		Todos:      result.Items,
		ListName:   result.ListName,
		TotalCount: int(result.TotalCount),
	}, nil
}
