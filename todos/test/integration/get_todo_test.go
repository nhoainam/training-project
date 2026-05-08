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

// TestGetTodo exercises the GetTodo RPC end-to-end against a real MySQL database
// seeded with the fixtures in testdata/.
//
// Fixture reference (testdata/todos.yml + testdata/todo_lists.yml):
//   - Todo 1: id=1, list_id=1, creator_id=101, title="Buy groceries", content="Milk, eggs, rice", status=PENDING
//   - List 1: id=1, name="Personal", owner_id=101
func TestGetTodo(t *testing.T) {
	t.Parallel()

	client, closer := newTestServerWithDB(t)
	defer closer()

	testCases := map[string]struct {
		ctx      context.Context
		args     *todov1.GetTodoRequest
		expected *todov1.GetTodoResponse
		wantErr  bool
		wantCode codes.Code
	}{
		"success: get existing todo": {
			ctx:  authCtx("101"),
			args: &todov1.GetTodoRequest{Name: "users/101/todo-lists/1/todos/1"},
			expected: &todov1.GetTodoResponse{
				Todo: &todov1.Todo{Title: "Buy groceries", Content: "Milk, eggs, rice"},
			},
		},
		"error: missing auth header returns unauthenticated": {
			ctx:      context.Background(),
			args:     &todov1.GetTodoRequest{Name: "users/101/todo-lists/1/todos/1"},
			wantErr:  true,
			wantCode: codes.Unauthenticated,
		},
		"error: invalid resource name format returns invalid argument": {
			ctx:      authCtx("101"),
			args:     &todov1.GetTodoRequest{Name: "invalid/resource/name"},
			wantErr:  true,
			wantCode: codes.InvalidArgument,
		},
		"error: empty resource name returns invalid argument": {
			ctx:      authCtx("101"),
			args:     &todov1.GetTodoRequest{Name: ""},
			wantErr:  true,
			wantCode: codes.InvalidArgument,
		},
		"error: resource user id does not match authenticated user returns permission denied": {
			ctx:      authCtx("999"),
			args:     &todov1.GetTodoRequest{Name: "users/101/todo-lists/1/todos/1"},
			wantErr:  true,
			wantCode: codes.PermissionDenied,
		},
		"error: todo not found returns not found": {
			ctx:      authCtx("101"),
			args:     &todov1.GetTodoRequest{Name: "users/101/todo-lists/1/todos/9999"},
			wantErr:  true,
			wantCode: codes.NotFound,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			resp, err := client.GetTodo(tc.ctx, tc.args)

			if tc.wantErr {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				assert.Equal(t, tc.wantCode, st.Code())
				return
			}

			require.NoError(t, err)
			require.NotNil(t, resp)
			assert.Equal(t, tc.expected.Todo.Title, resp.Todo.Title)
			assert.Equal(t, tc.expected.Todo.Content, resp.Todo.Content)
		})
	}
}
