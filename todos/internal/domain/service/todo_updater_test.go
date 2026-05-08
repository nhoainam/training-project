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

func TestTodoUpdater_Update(t *testing.T) {
	t.Parallel()

	listID := entity.TodoListID(1)
	userID := entity.UserID(100)
	todoID := entity.TodoID(10)
	newTitle := "Updated Title"
	newStatus := entity.TodoStatusDONE

	// Base test data
	existingTodoBase := entity.Todo{ID: todoID, Title: "Learn Go", Status: entity.TodoStatusPENDING}
	updatedTodoBase := entity.Todo{ID: todoID, Title: newTitle, Status: newStatus}

	reqInput := &input.TodoUpdater{
		Name: entity.TodoResourceName{
			UserID:     userID,
			TodoListID: listID,
			TodoID:     todoID,
		},
		Title:  &newTitle,
		Status: &newStatus,
	}

	type prepareFields struct {
		ctx          context.Context
		mockQueries  *mock.MockTodoQueriesGateway
		mockCommands *mock.MockTodoCommandsGateway
		mockBinder   *mock.MockBinder
	}

	type testcase struct {
		prepare  func(f *prepareFields)
		args     *input.TodoUpdater
		expected *output.TodoUpdater
		wantErr  bool
	}

	tests := map[string]testcase{
		"Success: Todo updated": {
			prepare: func(f *prepareFields) {
				// Create local copies to avoid data race
				existing := existingTodoBase
				updated := updatedTodoBase

				f.ctx = context.Background()

				f.mockBinder.EXPECT().Bind(gomock.Any()).Return(f.ctx).Times(1)
				f.mockQueries.EXPECT().
					Get(gomock.Any(), todoID, &gateway.GetTodoOptions{
						ListIDEq:    &listID,
						CreatorIDEq: &userID,
					}).
					Return(&existing, nil).
					Times(1)
				// We use gomock.Any() for the entity.Todo since time.Now() is set inside Update
				f.mockCommands.EXPECT().
					Update(gomock.Any(), gomock.Any()).
					Return(&updated, nil).
					Times(1)
				f.mockBinder.EXPECT().Commit(gomock.Any()).Return(nil).Times(1)
			},
			args:     reqInput,
			expected: &output.TodoUpdater{Todo: &updatedTodoBase},
			wantErr:  false,
		},
		"Error: Todo not found": {
			prepare: func(f *prepareFields) {
				f.ctx = context.Background()

				f.mockBinder.EXPECT().Bind(gomock.Any()).Return(f.ctx).Times(1)
				f.mockQueries.EXPECT().
					Get(gomock.Any(), todoID, gomock.Any()).
					Return(nil, nil).
					Times(1)
				f.mockBinder.EXPECT().Rollback(gomock.Any()).Return(nil).Times(1)
			},
			args:     reqInput,
			expected: nil,
			wantErr:  true,
		},
		"Error: Update failed": {
			prepare: func(f *prepareFields) {
				existing := existingTodoBase

				f.ctx = context.Background()

				f.mockBinder.EXPECT().Bind(gomock.Any()).Return(f.ctx).Times(1)
				f.mockQueries.EXPECT().
					Get(gomock.Any(), todoID, gomock.Any()).
					Return(&existing, nil).
					Times(1)
				f.mockCommands.EXPECT().
					Update(gomock.Any(), gomock.Any()).
					Return(nil, errors.New("db connection lost")).
					Times(1)
				f.mockBinder.EXPECT().Rollback(gomock.Any()).Return(nil).Times(1)
			},
			args:     reqInput,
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
				mockQueries:  mock.NewMockTodoQueriesGateway(ctrl),
				mockCommands: mock.NewMockTodoCommandsGateway(ctrl),
				mockBinder:   mock.NewMockBinder(ctrl),
			}

			if tt.prepare != nil {
				tt.prepare(f)
			}

			sut := NewTodoUpdater(f.mockQueries, f.mockCommands, f.mockBinder)

			res, err := sut.Update(f.ctx, tt.args)

			if (err != nil) != tt.wantErr {
				t.Errorf("TodoUpdater.Update() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if diff := cmp.Diff(tt.expected, res); diff != "" {
				t.Errorf("TodoUpdater.Update() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
