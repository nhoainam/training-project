package datastore_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/nhoainam/training-project/todos/internal/domain/entity"
	"github.com/nhoainam/training-project/todos/internal/domain/gateway"
	"github.com/nhoainam/training-project/todos/internal/infrastructure/datastore"
)

// Helper functions để cấp phát pointer nhanh
func ptrTodoListID(id int64) *entity.TodoListID        { v := entity.TodoListID(id); return &v }
func ptrUserID(id int64) *entity.UserID                { v := entity.UserID(id); return &v }
func ptrStatus(s entity.TodoStatus) *entity.TodoStatus { return &s }

func TestTodoReader_Get(t *testing.T) {
	t.Parallel()

	type args struct {
		todoID entity.TodoID
		opts   *gateway.GetTodoOptions
	}

	type testcase struct {
		args     args
		expected *entity.Todo
		wantErr  bool
	}

	testTables := map[string]testcase{
		"Success: Get existing todo with correct options": {
			args: args{
				todoID: entity.TodoID(1), // Todo 1: id=1, list_id=1, creator_id=101, title="Buy groceries"
				opts: &gateway.GetTodoOptions{
					ListIDEq:    ptrTodoListID(1),
					CreatorIDEq: ptrUserID(101),
				},
			},
			expected: &entity.Todo{
				ID:        1,
				ListID:    1,
				CreatorID: 101,
				Title:     "Buy groceries",
				Content:   "Milk, eggs, rice",
				Status:    entity.TodoStatusPENDING,
				Priority:  entity.PriorityMedium,
			},
			wantErr: false,
		},
		"Not Found: Correct ID but wrong ListID": {
			args: args{
				todoID: entity.TodoID(1),
				opts: &gateway.GetTodoOptions{
					ListIDEq: ptrTodoListID(99), // Sai ListID
				},
			},
			expected: nil,
			wantErr:  true,
		},
	}

	for name, tt := range testTables {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			reader := datastore.NewTodoReader()

			res, err := reader.Get(ctxWithReadDB, tt.args.todoID, tt.args.opts)

			if tt.wantErr != (err != nil) {
				t.Errorf("expected error: %v, got: %v", tt.wantErr, err)
			}
			if diff := cmp.Diff(tt.expected, res, cmpopts.IgnoreFields(entity.Todo{}, "DueDate", "CreatedAt", "UpdatedAt")); diff != "" {
				t.Errorf("unexpected result: %s", diff)
			}
		})
	}
}

func TestTodoReader_List(t *testing.T) {
	t.Parallel()

	type args struct {
		opts *gateway.ListTodosOptions
	}

	type testcase struct {
		args     args
		expected *gateway.OffsetPageResult[*entity.Todo]
		wantErr  bool
	}

	testTables := map[string]testcase{
		"Success: List filters by ListID, UserID and Status": {
			args: args{
				opts: &gateway.ListTodosOptions{
					Filter: &gateway.TodoFilter{
						ListIDEq:    ptrTodoListID(2),
						CreatorIDEq: ptrUserID(102),
						StatusEq:    ptrStatus(entity.TodoStatusIN_PROGRESS),
					},
					Pagination: &gateway.OffsetPage{Offset: 0, Limit: 5},
				},
			},
			expected: &gateway.OffsetPageResult[*entity.Todo]{
				ListName:   "Work",
				TotalCount: 1,
				Items: []*entity.Todo{
					{
						ID:        2,
						ListID:    2,
						CreatorID: 102,
						Title:     "Draft sprint plan",
						Content:   "Outline tasks for Sprint 12",
						Status:    entity.TodoStatusIN_PROGRESS,
						Priority:  entity.PriorityHigh,
					},
				},
				Page: &gateway.OffsetPage{Offset: 0, Limit: 5},
			},
			wantErr: false,
		},
		"Error: Parent list not found": {
			args: args{
				opts: &gateway.ListTodosOptions{
					Filter: &gateway.TodoFilter{
						ListIDEq:    ptrTodoListID(99),
						CreatorIDEq: ptrUserID(999),
					},
				},
			},
			expected: nil,
			wantErr:  true,
		},
	}

	for name, tt := range testTables {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			reader := datastore.NewTodoReader()

			res, err := reader.List(ctxWithReadDB, tt.args.opts)

			if tt.wantErr != (err != nil) {
				t.Errorf("expected error: %v, got: %v", tt.wantErr, err)
			}
			if diff := cmp.Diff(tt.expected, res, cmpopts.IgnoreFields(entity.Todo{}, "DueDate", "CreatedAt", "UpdatedAt")); diff != "" {
				t.Errorf("unexpected result: %s", diff)
			}
		})
	}
}
