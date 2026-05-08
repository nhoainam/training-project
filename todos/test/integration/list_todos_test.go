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

// TestListTodos exercises the ListTodos RPC end-to-end against a real MySQL database
// seeded with the fixtures in testdata/.
//
// Fixture reference (testdata/todos.yml + testdata/todo_lists.yml):
//   - List 1 (id=1, name="Personal", owner_id=101): Todo 1 — "Buy groceries", status=PENDING
//   - List 2 (id=2, name="Work",     owner_id=102): Todo 2 — "Draft sprint plan", status=IN_PROGRESS
func TestListTodos(t *testing.T) {
	t.Parallel()

	client, closer := newTestServerWithDB(t)
	defer closer()

	testCases := map[string]struct {
		ctx      context.Context
		args     *todov1.ListTodosRequest
		expected *todov1.ListTodosResponse
		wantErr  bool
		wantCode codes.Code
	}{
		"success: returns todos in list 1": {
			ctx:  authCtx("101"),
			args: &todov1.ListTodosRequest{Parent: "users/101/todo-lists/1"},
			expected: &todov1.ListTodosResponse{
				TotalCount: 1,
				ListName:   "Personal",
			},
		},
		"success: filter by IN_PROGRESS returns matching todos in list 2": {
			ctx: authCtx("102"),
			args: &todov1.ListTodosRequest{
				Parent: "users/102/todo-lists/2",
				Status: todov1.TodoStatus_IN_PROGRESS.Enum(),
			},
			expected: &todov1.ListTodosResponse{
				TotalCount: 1,
				ListName:   "Work",
			},
		},
		"success: filter by DONE returns empty for list 1 (has no DONE todos)": {
			ctx: authCtx("101"),
			args: &todov1.ListTodosRequest{
				Parent: "users/101/todo-lists/1",
				Status: todov1.TodoStatus_DONE.Enum(),
			},
			expected: &todov1.ListTodosResponse{
				TotalCount: 0,
				ListName:   "Personal",
			},
		},
		"error: missing auth header returns unauthenticated": {
			ctx:      context.Background(),
			args:     &todov1.ListTodosRequest{Parent: "users/101/todo-lists/1"},
			wantErr:  true,
			wantCode: codes.Unauthenticated,
		},
		"error: invalid parent resource name returns invalid argument": {
			ctx:      authCtx("101"),
			args:     &todov1.ListTodosRequest{Parent: "invalid-parent"},
			wantErr:  true,
			wantCode: codes.InvalidArgument,
		},
		"error: resource user id does not match authenticated user returns permission denied": {
			ctx:      authCtx("999"),
			args:     &todov1.ListTodosRequest{Parent: "users/101/todo-lists/1"},
			wantErr:  true,
			wantCode: codes.PermissionDenied,
		},
		"error: parent list not found returns not found": {
			ctx:      authCtx("999"),
			args:     &todov1.ListTodosRequest{Parent: "users/999/todo-lists/999"},
			wantErr:  true,
			wantCode: codes.NotFound,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			resp, err := client.ListTodos(tc.ctx, tc.args)

			if tc.wantErr {
				require.Error(t, err)
				st, ok := status.FromError(err)
				require.True(t, ok)
				assert.Equal(t, tc.wantCode, st.Code())
				return
			}

			require.NoError(t, err)
			require.NotNil(t, resp)
			assert.Equal(t, tc.expected.TotalCount, resp.TotalCount)
			if tc.expected.ListName != "" {
				assert.Equal(t, tc.expected.ListName, resp.ListName)
			}
		})
	}
}
