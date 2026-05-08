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

func TestTodoLister_List(t *testing.T) {
	t.Parallel()

	listID := entity.TodoListID(1)
	userID := entity.UserID(100)
	status := entity.TodoStatusPENDING

	reqInput := &input.TodoLister{
		Name: entity.TodoListResourceName{
			UserID:     userID,
			TodoListID: listID,
		},
		Status: &status,
		Limit:  10,
		Offset: 0,
	}

	todos := []*entity.Todo{
		{ID: 1, Title: "Learn Go", Status: status},
		{ID: 2, Title: "Write tests", Status: status},
	}

	expectedResult := &gateway.OffsetPageResult[*entity.Todo]{
		Items:      todos,
		TotalCount: 2,
		ListName:   "users/100/todo-lists/1",
		Page: &gateway.OffsetPage{
			Offset: 0,
			Limit:  10,
		},
	}

	type prepareFields struct {
		mockQueries *mock.MockTodoQueriesGateway
	}

	type args struct {
		ctx context.Context
		req *input.TodoLister
	}

	type testcase struct {
		prepare  func(f *prepareFields)
		args     args
		expected *output.TodoLister
		wantErr  bool
	}

	tests := map[string]testcase{
		"Success: Listed todos": {
			prepare: func(f *prepareFields) {
				f.mockQueries.EXPECT().
					List(gomock.Any(), &gateway.ListTodosOptions{
						Filter: &gateway.TodoFilter{
							ListIDEq:    &listID,
							CreatorIDEq: &userID,
							StatusEq:    &status,
						},
						Pagination: &gateway.OffsetPage{
							Offset: 0,
							Limit:  10,
						},
					}).
					Return(expectedResult, nil).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				req: reqInput,
			},
			expected: &output.TodoLister{
				Todos:      todos,
				ListName:   "users/100/todo-lists/1",
				TotalCount: 2,
			},
			wantErr: false,
		},
		"Error: Gateway DB error": {
			prepare: func(f *prepareFields) {
				f.mockQueries.EXPECT().
					List(gomock.Any(), gomock.Any()).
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

			sut := NewTodoLister(f.mockQueries)

			res, err := sut.List(tt.args.ctx, tt.args.req)

			if (err != nil) != tt.wantErr {
				t.Errorf("TodoLister.List() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if diff := cmp.Diff(tt.expected, res); diff != "" {
				t.Errorf("TodoLister.List() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
