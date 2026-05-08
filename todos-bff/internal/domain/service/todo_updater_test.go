package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"go.uber.org/mock/gomock"

	"github.com/nhoainam/training-project/todos-bff/internal/domain/entity"
	"github.com/nhoainam/training-project/todos-bff/internal/domain/gateway"
	"github.com/nhoainam/training-project/todos-bff/internal/domain/gateway/mock"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase/input"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase/output"
)

func TestTodoUpdater_UpdateTodo(t *testing.T) {
	t.Parallel()

	userID := int64(100)
	listID := int64(1)
	todoID := int64(10)
	newTitle := "Updated Title"
	newStatus := entity.TodoStatusDONE
	dueDate := time.Now().Add(24 * time.Hour)

	entityTodo := &entity.Todo{
		ID:        entity.TodoID(todoID),
		ListID:    entity.TodoListID(listID),
		CreatorID: entity.UserID(userID),
		Title:     newTitle,
		Status:    newStatus,
		DueDate:   &dueDate,
	}

	type fields struct {
		mockGateway *mock.MockTodoServiceCommandsGateway
	}

	type args struct {
		ctx context.Context
		in  *input.UpdateTodoInput
	}

	type testcase struct {
		prepare  func(f *fields)
		args     args
		expected *output.TodoOutput
		wantErr  bool
	}

	tests := map[string]testcase{
		"Success": {
			prepare: func(f *fields) {
				f.mockGateway.EXPECT().
					UpdateTodo(gomock.Any(), userID, listID, todoID, &gateway.UpdateTodoInput{
						Title:   &newTitle,
						Status:  &newStatus,
						DueDate: &dueDate,
					}).
					Return(entityTodo, nil).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				in: &input.UpdateTodoInput{
					UserID:  userID,
					ListID:  listID,
					TodoID:  todoID,
					Title:   &newTitle,
					Status:  &newStatus,
					DueDate: &dueDate,
				},
			},
			expected: &output.TodoOutput{
				Todo: entityTodo,
			},
			wantErr: false,
		},
		"Error: Gateway error": {
			prepare: func(f *fields) {
				f.mockGateway.EXPECT().
					UpdateTodo(gomock.Any(), userID, listID, todoID, gomock.Any()).
					Return(nil, errors.New("update failed")).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				in: &input.UpdateTodoInput{
					UserID:  userID,
					ListID:  listID,
					TodoID:  todoID,
					Title:   &newTitle,
					Status:  &newStatus,
					DueDate: &dueDate,
				},
			},
			expected: nil,
			wantErr:  true,
		},
	}

	for name, tt := range tests {
		tt := tt
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			f := &fields{
				mockGateway: mock.NewMockTodoServiceCommandsGateway(ctrl),
			}

			if tt.prepare != nil {
				tt.prepare(f)
			}

			sut := NewTodoUpdater(f.mockGateway)

			res, err := sut.UpdateTodo(tt.args.ctx, tt.args.in)

			if (err != nil) != tt.wantErr {
				t.Errorf("TodoUpdater.UpdateTodo() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if diff := cmp.Diff(tt.expected, res, cmpopts.IgnoreUnexported(entity.Todo{})); diff != "" {
				t.Errorf("TodoUpdater.UpdateTodo() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
