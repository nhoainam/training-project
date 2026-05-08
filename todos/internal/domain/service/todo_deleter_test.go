package service

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/nhoainam/training-project/todos/internal/domain/entity"
	"github.com/nhoainam/training-project/todos/internal/domain/gateway"
	"github.com/nhoainam/training-project/todos/internal/domain/gateway/mock"
	"github.com/nhoainam/training-project/todos/internal/usecase/input"
)

func TestTodoDeleter_Delete(t *testing.T) {
	t.Parallel()

	listID := entity.TodoListID(1)
	userID := entity.UserID(100)
	todoID := entity.TodoID(10)

	expectedTodo := &entity.Todo{ID: todoID, Title: "Learn Go"}

	reqInput := &input.TodoDeleter{
		Name: entity.TodoResourceName{
			UserID:     userID,
			TodoListID: listID,
			TodoID:     todoID,
		},
	}

	type prepareFields struct {
		mockQueries  *mock.MockTodoQueriesGateway
		mockCommands *mock.MockTodoCommandsGateway
	}

	type args struct {
		ctx context.Context
		req *input.TodoDeleter
	}

	type testcase struct {
		prepare func(f *prepareFields)
		args    args
		wantErr bool
	}

	tests := map[string]testcase{
		"Success: Todo deleted": {
			prepare: func(f *prepareFields) {
				f.mockQueries.EXPECT().
					Get(gomock.Any(), todoID, &gateway.GetTodoOptions{
						ListIDEq:    &listID,
						CreatorIDEq: &userID,
					}).
					Return(expectedTodo, nil).
					Times(1)
				f.mockCommands.EXPECT().
					Delete(gomock.Any(), todoID).
					Return(nil).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				req: reqInput,
			},
			wantErr: false,
		},
		"Error: Todo not found": {
			prepare: func(f *prepareFields) {
				f.mockQueries.EXPECT().
					Get(gomock.Any(), todoID, gomock.Any()).
					Return(nil, nil).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				req: reqInput,
			},
			wantErr: true,
		},
		"Error: Delete failed": {
			prepare: func(f *prepareFields) {
				f.mockQueries.EXPECT().
					Get(gomock.Any(), todoID, gomock.Any()).
					Return(expectedTodo, nil).
					Times(1)
				f.mockCommands.EXPECT().
					Delete(gomock.Any(), todoID).
					Return(errors.New("db connection lost")).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				req: reqInput,
			},
			wantErr: true,
		},
	}

	for name, tt := range tests {
		tt := tt
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			t.Cleanup(ctrl.Finish)

			f := &prepareFields{
				mockQueries:  mock.NewMockTodoQueriesGateway(ctrl),
				mockCommands: mock.NewMockTodoCommandsGateway(ctrl),
			}

			if tt.prepare != nil {
				tt.prepare(f)
			}

			sut := NewTodoDeleter(f.mockQueries, f.mockCommands)

			err := sut.Delete(tt.args.ctx, tt.args.req)

			if (err != nil) != tt.wantErr {
				t.Errorf("TodoDeleter.Delete() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
