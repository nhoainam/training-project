package datastore

import (
	"context"
	"fmt"

	"github.com/nhoainam/training-project/todos/internal/apperrors"
	"github.com/nhoainam/training-project/todos/internal/domain/entity"
	"github.com/nhoainam/training-project/todos/internal/domain/gateway"
	"github.com/nhoainam/training-project/todos/internal/infrastructure/query"
)

type todoWriter struct{}

func NewTodoWriter() gateway.TodoCommandsGateway {
	return &todoWriter{}
}

func (w *todoWriter) Create(ctx context.Context, todo *entity.Todo) (*entity.Todo, error) {
	db, err := DBFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("get db from context: %w", err)
	}

	if err := query.Use(db).Todo.WithContext(ctx).Create(todo); err != nil {
		return nil, fmt.Errorf("create todo: %w", err)
	}

	return todo, nil
}

func (w *todoWriter) Update(ctx context.Context, todo *entity.Todo) (*entity.Todo, error) {
	db, err := DBFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("get db from context: %w", err)
	}

	q := query.Use(db).Todo
	result, err := q.WithContext(ctx).Where(q.ID.Eq(int64(todo.ID))).Select(q.Title, q.Content, q.Status, q.DueDate, q.UpdatedAt).Updates(todo)
	if err != nil {
		return nil, fmt.Errorf("update todo: %w", err)
	}

	if result.RowsAffected == 0 {
		return nil, apperrors.NewNotFound("todo not found", nil, apperrors.WithMetadata("id", todo.ID))
	}

	return todo, nil
}

func (w *todoWriter) Delete(ctx context.Context, todoID entity.TodoID) error {
	db, err := DBFromContext(ctx)
	if err != nil {
		return fmt.Errorf("get db from context: %w", err)
	}

	q := query.Use(db).Todo
	result, err := q.WithContext(ctx).Where(q.ID.Eq(int64(todoID))).Delete()
	if err != nil {
		return fmt.Errorf("delete todo: %w", err)
	}

	if result.RowsAffected == 0 {
		return apperrors.NewNotFound("todo not found", nil)
	}

	return nil
}
