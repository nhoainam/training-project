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

func TestAuthLogoutService_Logout(t *testing.T) {
	t.Parallel()

	userID := int64(100)

	type fields struct {
		mockGateway *mock.MockUserServiceCommandsGateway
	}

	type args struct {
		ctx context.Context
		in  *input.LogoutInput
	}

	type testcase struct {
		prepare  func(f *fields)
		args     args
		expected *output.LogoutOutput
		wantErr  bool
	}

	tests := map[string]testcase{
		"Success": {
			prepare: func(f *fields) {
				f.mockGateway.EXPECT().
					Logout(gomock.Any(), userID).
					Return(nil).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				in: &input.LogoutInput{
					UserID: userID,
				},
			},
			expected: &output.LogoutOutput{},
			wantErr:  false,
		},
		"Error: Gateway error": {
			prepare: func(f *fields) {
				f.mockGateway.EXPECT().
					Logout(gomock.Any(), userID).
					Return(errors.New("logout failed")).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				in: &input.LogoutInput{
					UserID: userID,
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
				mockGateway: mock.NewMockUserServiceCommandsGateway(ctrl),
			}

			if tt.prepare != nil {
				tt.prepare(f)
			}

			sut := NewAuthLogoutService(f.mockGateway)

			res, err := sut.Logout(tt.args.ctx, tt.args.in)

			if (err != nil) != tt.wantErr {
				t.Errorf("AuthLogoutService.Logout() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if diff := cmp.Diff(tt.expected, res); diff != "" {
				t.Errorf("AuthLogoutService.Logout() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
