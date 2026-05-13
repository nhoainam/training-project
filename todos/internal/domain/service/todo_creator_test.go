package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"go.uber.org/mock/gomock"

	"github.com/nhoainam/training-project/todos/internal/domain/entity"
	"github.com/nhoainam/training-project/todos/internal/domain/gateway/mock"
	"github.com/nhoainam/training-project/todos/internal/usecase/input"
	"github.com/nhoainam/training-project/todos/internal/usecase/output"
)

func TestTodoCreator_Create(t *testing.T) {
	t.Parallel()

	// Common test variables
	listID := entity.TodoListID(1)
	userID := entity.UserID(100)
	dueDate := time.Now().Add(24 * time.Hour)

	reqInput := &input.TodoCreator{
		ListID:    listID,
		CreatorID: userID,
		Title:     "New Todo",
		Content:   "New Content",
		Status:    entity.TodoStatusPENDING,
		DueDate:   &dueDate,
	}

	expectedTodo := &entity.Todo{
		ListID:    listID,
		CreatorID: userID,
		Title:     "New Todo",
		Content:   "New Content",
		Status:    entity.TodoStatusPENDING,
		DueDate:   &dueDate,
	}

	type prepareFields struct {
		mockCommands *mock.MockTodoCommandsGateway
		mockBinder   *mock.MockBinder
	}

	type args struct {
		ctx context.Context
		req *input.TodoCreator
	}

	type testcase struct {
		prepare  func(f *prepareFields)
		args     args
		expected *output.TodoCreator
		wantErr  bool
	}

	tests := map[string]testcase{
		"Success: Todo created": {
			prepare: func(f *prepareFields) {
				f.mockBinder.EXPECT().Bind(gomock.Any()).Return(context.Background()).Times(1)
				f.mockCommands.EXPECT().
					Create(gomock.Any(), expectedTodo).
					Return(expectedTodo, nil).
					Times(1)
				f.mockBinder.EXPECT().Commit(gomock.Any()).Return(nil).Times(1)
			},
			args: args{
				ctx: context.Background(),
				req: reqInput,
			},
			expected: &output.TodoCreator{Todo: expectedTodo},
			wantErr:  false,
		},
		"Error: Gateway creation error": {
			prepare: func(f *prepareFields) {
				f.mockBinder.EXPECT().Bind(gomock.Any()).Return(context.Background()).Times(1)
				f.mockCommands.EXPECT().
					Create(gomock.Any(), expectedTodo).
					Return(nil, errors.New("db connection lost")).
					Times(1)
				f.mockBinder.EXPECT().Rollback(gomock.Any()).Return(nil).Times(1)
			},
			args: args{
				ctx: context.Background(),
				req: reqInput,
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
			t.Cleanup(ctrl.Finish)

			f := &prepareFields{
				mockCommands: mock.NewMockTodoCommandsGateway(ctrl),
				mockBinder:   mock.NewMockBinder(ctrl),
			}

			if tt.prepare != nil {
				tt.prepare(f)
			}

			sut := NewTodoCreator(f.mockCommands, f.mockBinder)

			res, err := sut.Create(tt.args.ctx, tt.args.req)

			if (err != nil) != tt.wantErr {
				t.Errorf("TodoCreator.Create() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if diff := cmp.Diff(tt.expected, res); diff != "" {
				t.Errorf("TodoCreator.Create() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
