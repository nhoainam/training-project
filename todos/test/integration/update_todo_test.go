package integration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	todov1 "github.com/nhoainam/training-project/todos/proto/todo/v1"
)

// TestUpdateTodo exercises the UpdateTodo RPC end-to-end against a real MySQL database.
// Each sub-test gets its own isolated database so write operations do not bleed.
//
// Fixture reference (testdata/todos.yml + testdata/todo_lists.yml):
//   - Todo 1: id=1, list_id=1, creator_id=101, title="Buy groceries", status=PENDING
func TestUpdateTodo(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		ctx      context.Context
		args     *todov1.UpdateTodoRequest
		expected *todov1.UpdateTodoResponse
		wantErr  bool
		wantCode codes.Code
	}{
		"success: update title only": {
			ctx: authCtx("101"),
			args: &todov1.UpdateTodoRequest{
				Todo:       &todov1.Todo{Name: "users/101/todo-lists/1/todos/1", Title: "Updated Title"},
				UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
			},
			expected: &todov1.UpdateTodoResponse{
				Todo: &todov1.Todo{Title: "Updated Title"},
			},
		},
		"success: update status only": {
			ctx: authCtx("101"),
			args: &todov1.UpdateTodoRequest{
				Todo:       &todov1.Todo{Name: "users/101/todo-lists/1/todos/1", Status: todov1.TodoStatus_DONE},
				UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"status"}},
			},
			expected: &todov1.UpdateTodoResponse{
				Todo: &todov1.Todo{Status: todov1.TodoStatus_DONE},
			},
		},
		"success: update multiple fields at once": {
			ctx: authCtx("101"),
			args: &todov1.UpdateTodoRequest{
				Todo: &todov1.Todo{
					Name:    "users/101/todo-lists/1/todos/1",
					Title:   "New Title",
					Content: "New Content",
				},
				UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title", "content"}},
			},
			expected: &todov1.UpdateTodoResponse{
				Todo: &todov1.Todo{
					Title:   "New Title",
					Content: "New Content",
				},
			},
		},
		"error: nil todo in request returns invalid argument": {
			ctx: authCtx("101"),
			args: &todov1.UpdateTodoRequest{
				Todo:       nil,
				UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
			},
			wantErr:  true,
			wantCode: codes.InvalidArgument,
		},
		"error: missing update mask returns invalid argument": {
			ctx: authCtx("101"),
			args: &todov1.UpdateTodoRequest{
				Todo: &todov1.Todo{Name: "users/101/todo-lists/1/todos/1", Title: "Title"},
			},
			wantErr:  true,
			wantCode: codes.InvalidArgument,
		},
		"error: missing auth header returns unauthenticated": {
			ctx: context.Background(),
			args: &todov1.UpdateTodoRequest{
				Todo:       &todov1.Todo{Name: "users/101/todo-lists/1/todos/1"},
				UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
			},
			wantErr:  true,
			wantCode: codes.Unauthenticated,
		},
		"error: invalid resource name returns invalid argument": {
			ctx: authCtx("101"),
			args: &todov1.UpdateTodoRequest{
				Todo:       &todov1.Todo{Name: "bad-resource-name"},
				UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
			},
			wantErr:  true,
			wantCode: codes.InvalidArgument,
		},
		"error: resource user id does not match authenticated user returns permission denied": {
			ctx: authCtx("999"),
			args: &todov1.UpdateTodoRequest{
				Todo:       &todov1.Todo{Name: "users/101/todo-lists/1/todos/1", Title: "Title"},
				UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
			},
			wantErr:  true,
			wantCode: codes.PermissionDenied,
		},
		"error: todo not found returns not found": {
			ctx: authCtx("101"),
			args: &todov1.UpdateTodoRequest{
				Todo:       &todov1.Todo{Name: "users/101/todo-lists/1/todos/9999", Title: "Title"},
				UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
			},
			wantErr:  true,
			wantCode: codes.NotFound,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			client, closer := newTestServerWithDB(t)
			defer closer()

			resp, err := client.UpdateTodo(tc.ctx, tc.args)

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

			for _, path := range tc.args.UpdateMask.Paths {
				switch path {
				case "title":
					assert.Equal(t, tc.expected.Todo.Title, resp.Todo.Title)
				case "content":
					assert.Equal(t, tc.expected.Todo.Content, resp.Todo.Content)
				case "status":
					assert.Equal(t, tc.expected.Todo.Status, resp.Todo.Status)
				}
			}
		})
	}
}
