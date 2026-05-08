package service

import (
	"context"
	"time"

	"github.com/nhoainam/training-project/todos/internal/apperrors"
	"github.com/nhoainam/training-project/todos/internal/domain/entity"
	"github.com/nhoainam/training-project/todos/internal/domain/gateway"
	"github.com/nhoainam/training-project/todos/internal/usecase"
	"github.com/nhoainam/training-project/todos/internal/usecase/input"
	"github.com/nhoainam/training-project/todos/internal/usecase/output"
)

type todoUpdater struct {
	todoQueriesGateway  gateway.TodoQueriesGateway
	todoCommandsGateway gateway.TodoCommandsGateway
	binder              gateway.Binder
}

// NewTodoUpdater creates a new TodoUpdater service.
func NewTodoUpdater(q gateway.TodoQueriesGateway, c gateway.TodoCommandsGateway, b gateway.Binder) usecase.TodoUpdater {
	return &todoUpdater{
		todoQueriesGateway:  q,
		todoCommandsGateway: c,
		binder:              b,
	}
}

// Update implements the Read-Modify-Write pattern:
// 1. Fetch the existing todo to ensure it exists.
// 2. Apply only the fields present in the input DTO.
// 3. Persist the changes.
func (u *todoUpdater) Update(ctx context.Context, in *input.TodoUpdater) (out *output.TodoUpdater, err error) {
	ctx = u.binder.Bind(ctx)
	defer func() {
		if err != nil {
			_ = u.binder.Rollback(ctx)
		} else {
			_ = u.binder.Commit(ctx)
		}
	}()

	listID := in.Name.TodoListID
	userID := in.Name.UserID
	var existing *entity.Todo
	existing, err = u.todoQueriesGateway.Get(ctx, in.Name.TodoID, &gateway.GetTodoOptions{
		ListIDEq:    &listID,
		CreatorIDEq: &userID,
	})
	if err != nil {
		return nil, err
	}
	if existing == nil {
		err = apperrors.NewNotFound("todo not found", nil)
		return nil, err
	}
	if in.Title != nil {
		existing.Title = *in.Title
	}
	if in.Content != nil {
		existing.Content = *in.Content
	}
	if in.Status != nil {
		existing.Status = *in.Status
	}
	if in.DueDate != nil {
		existing.DueDate = in.DueDate
	}
	existing.UpdatedAt = time.Now()

	var updated *entity.Todo
	updated, err = u.todoCommandsGateway.Update(ctx, existing)
	if err != nil {
		return nil, err
	}
	return &output.TodoUpdater{Todo: updated}, nil
}
