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

func TestTodoCreator_Create(t *testing.T) {
	t.Parallel()

	userID := int64(100)
	listID := int64(1)
	dueDate := time.Now().Add(24 * time.Hour)

	entityTodo := &entity.Todo{
		ID:        10,
		ListID:    entity.TodoListID(listID),
		CreatorID: entity.UserID(userID),
		Title:     "New Todo",
		Content:   "New Content",
		Status:    entity.TodoStatusPENDING,
		DueDate:   &dueDate,
	}

	type fields struct {
		mockGateway *mock.MockTodoServiceCommandsGateway
	}

	type args struct {
		ctx   context.Context
		input *input.CreateTodoInput
	}

	type testcase struct {
		prepare  func(f *fields)
		args     args
		expected *output.CreateTodoOutput
		wantErr  bool
	}

	tests := map[string]testcase{
		"Success": {
			prepare: func(f *fields) {
				f.mockGateway.EXPECT().
					CreateTodo(gomock.Any(), userID, listID, &gateway.CreateTodoInput{
						Title:   "New Todo",
						Content: "New Content",
						Status:  entity.TodoStatusPENDING,
						DueDate: &dueDate,
					}).
					Return(entityTodo, nil).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				input: &input.CreateTodoInput{
					UserID:  userID,
					ListID:  listID,
					Title:   "New Todo",
					Content: "New Content",
					Status:  entity.TodoStatusPENDING,
					DueDate: &dueDate,
				},
			},
			expected: &output.CreateTodoOutput{
				Todo: entityTodo,
			},
			wantErr: false,
		},
		"Error: Gateway error": {
			prepare: func(f *fields) {
				f.mockGateway.EXPECT().
					CreateTodo(gomock.Any(), userID, listID, gomock.Any()).
					Return(nil, errors.New("creation failed")).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				input: &input.CreateTodoInput{
					UserID:  userID,
					ListID:  listID,
					Title:   "New Todo",
					Content: "New Content",
					Status:  entity.TodoStatusPENDING,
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

			sut := NewTodoCreator(f.mockGateway)

			res, err := sut.Create(tt.args.ctx, tt.args.input)

			if (err != nil) != tt.wantErr {
				t.Errorf("TodoCreator.Create() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if diff := cmp.Diff(tt.expected, res, cmpopts.IgnoreUnexported(entity.Todo{})); diff != "" {
				t.Errorf("TodoCreator.Create() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
