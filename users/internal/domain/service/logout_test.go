package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.uber.org/mock/gomock"

	"github.com/nhoainam/training-project/users/internal/domain/gateway/mock"
	"github.com/nhoainam/training-project/users/internal/usecase/input"
	"github.com/nhoainam/training-project/users/internal/usecase/output"
)

func TestLogoutService_Logout(t *testing.T) {
	t.Parallel()

	userID := int64(100)

	reqInput := &input.LogoutInput{
		UserID: userID,
	}

	type prepareFields struct {
		mockGateway *mock.MockUserCommandsGateway
	}

	type args struct {
		ctx context.Context
		req *input.LogoutInput
	}

	type testcase struct {
		prepare  func(f *prepareFields)
		args     args
		expected *output.LogoutOutput
		wantErr  bool
	}

	tests := map[string]testcase{
		"Success: User logged out": {
			prepare: func(f *prepareFields) {
				f.mockGateway.EXPECT().
					Logout(gomock.Any(), userID).
					Return(nil).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				req: reqInput,
			},
			expected: &output.LogoutOutput{},
			wantErr:  false,
		},
		"Error: Logout failed": {
			prepare: func(f *prepareFields) {
				f.mockGateway.EXPECT().
					Logout(gomock.Any(), userID).
					Return(errors.New("db error")).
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
				mockGateway: mock.NewMockUserCommandsGateway(ctrl),
			}

			if tt.prepare != nil {
				tt.prepare(f)
			}

			sut := NewUserLogoutService(f.mockGateway)

			res, err := sut.Logout(tt.args.ctx, tt.args.req)

			if (err != nil) != tt.wantErr {
				t.Errorf("LogoutService.Logout() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if diff := cmp.Diff(tt.expected, res); diff != "" {
				t.Errorf("LogoutService.Logout() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
