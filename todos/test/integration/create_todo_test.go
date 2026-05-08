package integration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	todov1 "github.com/nhoainam/training-project/todos/proto/todo/v1"
)

// TestCreateTodo exercises the CreateTodo RPC end-to-end against a real MySQL database.
// Each sub-test gets its own isolated database containing the fixtures from testdata/
// so that write operations do not bleed across test cases.
//
// Fixture reference (testdata/todo_lists.yml):
//   - List 1: id=1, name="Personal", owner_id=101
func TestCreateTodo(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		ctx      context.Context
		args     *todov1.CreateTodoRequest
		expected *todov1.CreateTodoResponse
		wantErr  bool
		wantCode codes.Code
	}{
		"success: creates todo with all fields": {
			ctx: authCtx("101"),
			args: &todov1.CreateTodoRequest{
				Parent: "users/101/todo-lists/1",
				Todo: &todov1.Todo{
					Title:   "Buy groceries",
					Content: "Milk, eggs, bread",
					Status:  todov1.TodoStatus_PENDING,
				},
			},
			expected: &todov1.CreateTodoResponse{
				Todo: &todov1.Todo{Title: "Buy groceries"},
			},
		},
		"success: creates todo with in-progress status": {
			ctx: authCtx("101"),
			args: &todov1.CreateTodoRequest{
				Parent: "users/101/todo-lists/1",
				Todo: &todov1.Todo{
					Title:   "Work on feature",
					Content: "Implement the new API",
					Status:  todov1.TodoStatus_IN_PROGRESS,
				},
			},
			expected: &todov1.CreateTodoResponse{
				Todo: &todov1.Todo{Title: "Work on feature"},
			},
		},
		"error: nil todo in request returns invalid argument": {
			ctx: authCtx("101"),
			args: &todov1.CreateTodoRequest{
				Parent: "users/101/todo-lists/1",
				Todo:   nil,
			},
			wantErr:  true,
			wantCode: codes.InvalidArgument,
		},
		"error: missing auth header returns unauthenticated": {
			ctx: context.Background(),
			args: &todov1.CreateTodoRequest{
				Parent: "users/101/todo-lists/1",
				Todo:   &todov1.Todo{Title: "Test", Content: "Test"},
			},
			wantErr:  true,
			wantCode: codes.Unauthenticated,
		},
		"error: invalid parent resource name returns invalid argument": {
			ctx: authCtx("101"),
			args: &todov1.CreateTodoRequest{
				Parent: "bad-parent",
				Todo:   &todov1.Todo{Title: "Test", Content: "Test"},
			},
			wantErr:  true,
			wantCode: codes.InvalidArgument,
		},
		"error: resource user id does not match authenticated user returns permission denied": {
			ctx: authCtx("999"),
			args: &todov1.CreateTodoRequest{
				Parent: "users/101/todo-lists/1",
				Todo:   &todov1.Todo{Title: "Test", Content: "Test"},
			},
			wantErr:  true,
			wantCode: codes.PermissionDenied,
		},
		"error: empty title fails validation returns invalid argument": {
			ctx: authCtx("101"),
			args: &todov1.CreateTodoRequest{
				Parent: "users/101/todo-lists/1",
				Todo:   &todov1.Todo{Title: "", Content: "Some content"},
			},
			wantErr:  true,
			wantCode: codes.InvalidArgument,
		},
		"error: empty content fails validation returns invalid argument": {
			ctx: authCtx("101"),
			args: &todov1.CreateTodoRequest{
				Parent: "users/101/todo-lists/1",
				Todo:   &todov1.Todo{Title: "Some title", Content: ""},
			},
			wantErr:  true,
			wantCode: codes.InvalidArgument,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			client, closer := newTestServerWithDB(t)
			defer closer()

			resp, err := client.CreateTodo(tc.ctx, tc.args)

			if tc.wantErr {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				assert.Equal(t, tc.wantCode, st.Code())
				return
			}

			require.NoError(t, err)
			require.NotNil(t, resp)
			require.NotNil(t, resp.Todo)
			assert.Equal(t, tc.expected.Todo.Title, resp.Todo.Title)
		})
	}
}
