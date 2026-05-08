package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.uber.org/mock/gomock"

	"github.com/nhoainam/training-project/todos/internal/domain/entity"
	"github.com/nhoainam/training-project/todos/internal/domain/gateway"
	"github.com/nhoainam/training-project/todos/internal/domain/gateway/mock"
	"github.com/nhoainam/training-project/todos/internal/usecase/input"
	"github.com/nhoainam/training-project/todos/internal/usecase/output"
)

func TestTodoGetter_Get(t *testing.T) {
	t.Parallel()

	// Các biến dùng chung cho test
	listID := entity.TodoListID(1)
	userID := entity.UserID(100)
	todoID := entity.TodoID(10)

	expectedTodo := &entity.Todo{ID: todoID, Title: "Learn Go"}

	// Dummy Input
	reqInput := &input.TodoGetter{
		Name: entity.TodoResourceName{
			UserID:     userID,
			TodoListID: listID,
			TodoID:     todoID,
		},
	}

	type prepareFields struct {
		mockQueries *mock.MockTodoQueriesGateway
	}

	type args struct {
		ctx context.Context
		req *input.TodoGetter
	}

	type testcase struct {
		prepare  func(f *prepareFields)
		args     args
		expected *output.TodoGetter
		wantErr  bool
	}

	tests := map[string]testcase{
		"Success: Todo found": {
			prepare: func(f *prepareFields) {
				f.mockQueries.EXPECT().
					Get(gomock.Any(), todoID, &gateway.GetTodoOptions{
						ListIDEq:    &listID,
						CreatorIDEq: &userID,
					}).
					Return(expectedTodo, nil).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				req: reqInput,
			},
			expected: &output.TodoGetter{Todo: expectedTodo},
			wantErr:  false,
		},
		"Error: Todo not found": {
			prepare: func(f *prepareFields) {
				f.mockQueries.EXPECT().
					Get(gomock.Any(), todoID, gomock.Any()).
					Return(nil, nil). // Gateway trả về nil, nil
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				req: reqInput,
			},
			expected: nil,
			wantErr:  true,
		},
		"Error: Gateway DB error": {
			prepare: func(f *prepareFields) {
				f.mockQueries.EXPECT().
					Get(gomock.Any(), todoID, gomock.Any()).
					Return(nil, errors.New("db connection lost")).
					Times(1)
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
				mockQueries: mock.NewMockTodoQueriesGateway(ctrl),
			}

			if tt.prepare != nil {
				tt.prepare(f)
			}

			sut := NewTodoGetter(f.mockQueries)

			res, err := sut.Get(tt.args.ctx, tt.args.req)

			if (err != nil) != tt.wantErr {
				t.Errorf("TodoGetter.Get() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if diff := cmp.Diff(tt.expected, res); diff != "" {
				t.Errorf("TodoGetter.Get() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
