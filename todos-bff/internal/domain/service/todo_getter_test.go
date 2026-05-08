package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"go.uber.org/mock/gomock"

	"github.com/nhoainam/training-project/todos-bff/internal/domain/entity"
	"github.com/nhoainam/training-project/todos-bff/internal/domain/gateway"
	"github.com/nhoainam/training-project/todos-bff/internal/domain/gateway/mock"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase/input"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase/output"
)

func TestTodoService_GetTodo(t *testing.T) {
	t.Parallel()

	userID := int64(100)
	listID := int64(1)
	todoID := int64(10)

	entityTodo := &entity.Todo{
		ID:        entity.TodoID(todoID),
		ListID:    entity.TodoListID(listID),
		CreatorID: entity.UserID(userID),
		Title:     "Learn Go",
	}

	type fields struct {
		mockGateway *mock.MockTodoServiceQueriesGateway
	}

	type args struct {
		ctx context.Context
		in  *input.GetTodoInput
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
					GetTodo(gomock.Any(), userID, listID, todoID).
					Return(entityTodo, nil).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				in: &input.GetTodoInput{
					UserID: userID,
					ListID: listID,
					TodoID: todoID,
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
					GetTodo(gomock.Any(), userID, listID, todoID).
					Return(nil, errors.New("not found")).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				in: &input.GetTodoInput{
					UserID: userID,
					ListID: listID,
					TodoID: todoID,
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
				mockGateway: mock.NewMockTodoServiceQueriesGateway(ctrl),
			}

			if tt.prepare != nil {
				tt.prepare(f)
			}

			sut := NewTodoService(f.mockGateway)

			res, err := sut.GetTodo(tt.args.ctx, tt.args.in)

			if (err != nil) != tt.wantErr {
				t.Errorf("TodoService.GetTodo() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if diff := cmp.Diff(tt.expected, res, cmpopts.IgnoreUnexported(entity.Todo{})); diff != "" {
				t.Errorf("TodoService.GetTodo() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestTodoService_ListTodos(t *testing.T) {
	t.Parallel()

	userID := int64(100)
	listID := int64(1)

	todos := []*entity.Todo{
		{ID: 1, ListID: entity.TodoListID(listID), CreatorID: entity.UserID(userID), Title: "Learn Go"},
		{ID: 2, ListID: entity.TodoListID(listID), CreatorID: entity.UserID(userID), Title: "Write tests"},
	}

	pageResult := &gateway.OffsetPageResult[*entity.Todo]{
		Items:      todos,
		TotalCount: 2,
		ListName:   "some-list-name",
		Page: &gateway.OffsetPage{
			Limit:  10,
			Offset: 0,
		},
	}

	type fields struct {
		mockGateway *mock.MockTodoServiceQueriesGateway
	}

	type args struct {
		ctx context.Context
		in  *input.ListTodosInput
	}

	type testcase struct {
		prepare  func(f *fields)
		args     args
		expected *output.TodoListOutput
		wantErr  bool
	}

	tests := map[string]testcase{
		"Success": {
			prepare: func(f *fields) {
				f.mockGateway.EXPECT().
					ListTodos(gomock.Any(), userID, listID, &gateway.ListTodosOptions{
						Pagination: &gateway.OffsetPage{
							Limit:  10,
							Offset: 0,
						},
					}).
					Return(pageResult, nil).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				in: &input.ListTodosInput{
					UserID: userID,
					ListID: listID,
					Limit:  10,
					Offset: 0,
				},
			},
			expected: &output.TodoListOutput{
				Todos:      todos,
				ListName:   "some-list-name",
				TotalCount: 2,
			},
			wantErr: false,
		},
		"Error: Gateway error": {
			prepare: func(f *fields) {
				f.mockGateway.EXPECT().
					ListTodos(gomock.Any(), userID, listID, gomock.Any()).
					Return(nil, errors.New("db error")).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				in: &input.ListTodosInput{
					UserID: userID,
					ListID: listID,
					Limit:  10,
					Offset: 0,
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
				mockGateway: mock.NewMockTodoServiceQueriesGateway(ctrl),
			}

			if tt.prepare != nil {
				tt.prepare(f)
			}

			sut := NewTodoService(f.mockGateway)

			res, err := sut.ListTodos(tt.args.ctx, tt.args.in)

			if (err != nil) != tt.wantErr {
				t.Errorf("TodoService.ListTodos() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if diff := cmp.Diff(tt.expected, res, cmpopts.IgnoreUnexported(entity.Todo{})); diff != "" {
				t.Errorf("TodoService.ListTodos() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
