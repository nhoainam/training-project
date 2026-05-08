package input

import (
	"time"

	"github.com/nhoainam/training-project/todos-bff/internal/domain/entity"
)

type GetTodoInput struct {
	UserID int64
	ListID int64
	TodoID int64
}

type CreateTodoInput struct {
	UserID  int64
	ListID  int64
	Title   string
	Content string
	DueDate *time.Time
	Status  entity.TodoStatus
}

type UpdateTodoInput struct {
	UserID  int64
	ListID  int64
	TodoID  int64
	Title   *string
	Content *string
	Status  *entity.TodoStatus
	DueDate *time.Time
}

type ListTodosInput struct {
	UserID int64
	ListID int64
	Limit  int
	Offset int
}

type DeleteTodoInput struct {
	UserID int64
	ListID int64
	TodoID int64
}
