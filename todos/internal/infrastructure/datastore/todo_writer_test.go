package datastore_test

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/stretchr/testify/require"

	"github.com/nhoainam/training-project/todos/internal/domain/entity"
	"github.com/nhoainam/training-project/todos/internal/infrastructure/datastore"
	"github.com/nhoainam/training-project/todos/internal/testutil"
)

func TestTodoWriter_Create(t *testing.T) {
	t.Parallel()

	type args struct {
		todo *entity.Todo
	}

	type testcase struct {
		args     args
		expected *entity.Todo
		wantErr  bool
	}

	testTables := map[string]testcase{
		"Create: successfully inserts into MySQL": {
			args: args{
				todo: &entity.Todo{
					ListID:    1,
					CreatorID: 100,
					Title:     "Write to MySQL",
					Status:    entity.TodoStatusPENDING,
				},
			},
			expected: &entity.Todo{
				ListID:    1,
				CreatorID: 100,
				Title:     "Write to MySQL",
				Status:    entity.TodoStatusPENDING,
			},
			wantErr: false,
		},
	}

	for name, tt := range testTables {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			db, _ := testutil.InitDB(t)
			ctx := datastore.WithDB(context.Background(), db)
			writer := datastore.NewTodoWriter()

			created, err := writer.Create(ctx, tt.args.todo)

			if tt.wantErr != (err != nil) {
				t.Errorf("expected error: %v, got: %v", tt.wantErr, err)
			}
			if !tt.wantErr {
				if diff := cmp.Diff(tt.expected, created, cmpopts.IgnoreFields(entity.Todo{}, "ID", "DueDate", "CreatedAt", "UpdatedAt")); diff != "" {
					t.Errorf("unexpected result: %s", diff)
				}
			}
		})
	}
}

func TestTodoWriter_Update(t *testing.T) {
	t.Parallel()

	type args struct {
		seed       *entity.Todo
		updateFunc func(seed *entity.Todo) *entity.Todo
	}

	type testcase struct {
		args     args
		expected *entity.Todo
		wantErr  bool
	}

	testTables := map[string]testcase{
		"Update: successfully updates fields": {
			args: args{
				seed: &entity.Todo{
					ListID:    1,
					CreatorID: 100,
					Title:     "Old Title",
					Status:    entity.TodoStatusPENDING,
				},
				updateFunc: func(seed *entity.Todo) *entity.Todo {
					todo := *seed // copy
					todo.Title = "Updated Title"
					todo.Status = entity.TodoStatusDONE
					return &todo
				},
			},
			expected: &entity.Todo{
				ListID:    1,
				CreatorID: 100,
				Title:     "Updated Title",
				Status:    entity.TodoStatusDONE,
			},
			wantErr: false,
		},
	}

	for name, tt := range testTables {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			db, _ := testutil.InitDB(t)
			ctx := datastore.WithDB(context.Background(), db)
			writer := datastore.NewTodoWriter()

			if tt.args.seed != nil {
				require.NoError(t, db.Create(tt.args.seed).Error)
			}

			todoToUpdate := tt.args.updateFunc(tt.args.seed)
			updated, err := writer.Update(ctx, todoToUpdate)

			if tt.wantErr != (err != nil) {
				t.Errorf("expected error: %v, got: %v", tt.wantErr, err)
			}
			if !tt.wantErr {
				var dbRecord entity.Todo
				err = db.First(&dbRecord, updated.ID).Error
				require.NoError(t, err)

				if diff := cmp.Diff(tt.expected, &dbRecord, cmpopts.IgnoreFields(entity.Todo{}, "ID", "DueDate", "CreatedAt", "UpdatedAt")); diff != "" {
					t.Errorf("unexpected result: %s", diff)
				}
			}
		})
	}
}

func TestTodoWriter_Delete(t *testing.T) {
	t.Parallel()

	type args struct {
		seed *entity.Todo
	}

	type testcase struct {
		args    args
		wantErr bool
	}

	testTables := map[string]testcase{
		"Delete: successfully removes record": {
			args: args{
				seed: &entity.Todo{
					ListID:    1,
					CreatorID: 100,
					Title:     "To be deleted",
					Status:    entity.TodoStatusPENDING,
				},
			},
			wantErr: false,
		},
	}

	for name, tt := range testTables {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			db, _ := testutil.InitDB(t)
			ctx := datastore.WithDB(context.Background(), db)
			writer := datastore.NewTodoWriter()

			var id entity.TodoID
			if tt.args.seed != nil {
				require.NoError(t, db.Create(tt.args.seed).Error)
				id = tt.args.seed.ID
			}

			err := writer.Delete(ctx, id)

			if tt.wantErr != (err != nil) {
				t.Errorf("expected error: %v, got: %v", tt.wantErr, err)
			}
			if !tt.wantErr {
				var count int64
				db.Model(&entity.Todo{}).Where("id = ?", id).Count(&count)
				require.Equal(t, int64(0), count)
			}
		})
	}
}
