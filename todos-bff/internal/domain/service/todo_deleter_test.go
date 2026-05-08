package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.uber.org/mock/gomock"

	"github.com/nhoainam/training-project/todos-bff/internal/domain/gateway/mock"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase/input"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase/output"
)

func TestTodoDeleter_DeleteTodo(t *testing.T) {
	t.Parallel()

	userID := int64(100)
	listID := int64(1)
	todoID := int64(10)

	type fields struct {
		mockGateway *mock.MockTodoServiceCommandsGateway
	}

	type args struct {
		ctx context.Context
		in  *input.DeleteTodoInput
	}

	type testcase struct {
		prepare  func(f *fields)
		args     args
		expected *output.DeleteTodoOutput
		wantErr  bool
	}

	tests := map[string]testcase{
		"Success": {
			prepare: func(f *fields) {
				f.mockGateway.EXPECT().
					DeleteTodo(gomock.Any(), userID, listID, todoID).
					Return(nil).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				in: &input.DeleteTodoInput{
					UserID: userID,
					ListID: listID,
					TodoID: todoID,
				},
			},
			expected: &output.DeleteTodoOutput{},
			wantErr:  false,
		},
		"Error: Gateway error": {
			prepare: func(f *fields) {
				f.mockGateway.EXPECT().
					DeleteTodo(gomock.Any(), userID, listID, todoID).
					Return(errors.New("delete failed")).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				in: &input.DeleteTodoInput{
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
				mockGateway: mock.NewMockTodoServiceCommandsGateway(ctrl),
			}

			if tt.prepare != nil {
				tt.prepare(f)
			}

			sut := NewTodoDeleter(f.mockGateway)

			res, err := sut.DeleteTodo(tt.args.ctx, tt.args.in)

			if (err != nil) != tt.wantErr {
				t.Errorf("TodoDeleter.DeleteTodo() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if diff := cmp.Diff(tt.expected, res); diff != "" {
				t.Errorf("TodoDeleter.DeleteTodo() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
