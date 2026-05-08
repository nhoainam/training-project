package gateway

import (
	"context"

	"github.com/nhoainam/training-project/todos/internal/domain/entity"
)

// Phase 2: TodoCommandsGateway interface — write operations (Create, Update, Delete). See resources/phase-02-database-di.md

//go:generate go run go.uber.org/mock/mockgen@latest -destination=mock/todo_commands_mock.go -package=mock -source=todo_commands.go
type TodoCommandsGateway interface {
	Create(ctx context.Context, todo *entity.Todo) (*entity.Todo, error)
	Delete(ctx context.Context, todoID entity.TodoID) error
	Update(ctx context.Context, todo *entity.Todo) (*entity.Todo, error)
}
