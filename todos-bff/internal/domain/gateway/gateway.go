package gateway

import (
	"context"
	"time"

	"github.com/nhoainam/training-project/todos-bff/internal/domain/entity"
)

//go:generate go run go.uber.org/mock/mockgen@latest -destination=mock/gateway_mock.go -package=mock -source=gateway.go

// UserServiceQueriesGateway defines read operations for users.
type UserServiceQueriesGateway interface {
	Login(ctx context.Context, username, password string) (*entity.User, string, error)
	BatchGetUsers(ctx context.Context, ids []int64) ([]*entity.User, error)
}

// UserServiceCommandsGateway defines write operations for users.
type UserServiceCommandsGateway interface {
	Logout(ctx context.Context, userID int64) error
	Register(ctx context.Context, username, password string) (*entity.User, error)
}

// TodoServiceQueriesGateway defines read operations for todos.
type TodoServiceQueriesGateway interface {
	GetTodo(ctx context.Context, userID, listID, todoID int64) (*entity.Todo, error)
	ListTodos(ctx context.Context, userID, listID int64, opts *ListTodosOptions) (*OffsetPageResult[*entity.Todo], error)
}

// TodoServiceCommandsGateway defines write operations for todos.
type TodoServiceCommandsGateway interface {
	CreateTodo(ctx context.Context, userID, listID int64, input *CreateTodoInput) (*entity.Todo, error)
	UpdateTodo(ctx context.Context, userID, listID, todoID int64, input *UpdateTodoInput) (*entity.Todo, error)
	DeleteTodo(ctx context.Context, userID, listID, todoID int64) error
}

// OffsetPage holds pagination parameters for offset-based queries.
type OffsetPage struct {
	Offset int
	Limit  int
}

// OffsetPageResult is a generic paginated result set.
type OffsetPageResult[T any] struct {
	Items      []T
	TotalCount int64
	ListName   string
	Page       *OffsetPage
}

// TodoFilter holds optional filter conditions for listing todos.
type TodoFilter struct {
	StatusEq   *entity.TodoStatus
	PriorityEq *entity.Priority
	DueDateGTE *time.Time
	DueDateLTE *time.Time
}

type GetTodoOptions struct{}

type ListTodosOptions struct {
	Filter     *TodoFilter
	Pagination *OffsetPage
}

type UpdateTodoInput struct {
	Title   *string
	Content *string
	Status  *entity.TodoStatus
	DueDate *time.Time
}

type CreateTodoInput struct {
	Title   string
	Content string
	Status  entity.TodoStatus
	DueDate *time.Time
}

type DeleteTodoInput struct{}
