package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.uber.org/mock/gomock"

	"github.com/nhoainam/training-project/users/internal/domain/entity"
	"github.com/nhoainam/training-project/users/internal/domain/gateway/mock"
	"github.com/nhoainam/training-project/users/internal/usecase/input"
	"github.com/nhoainam/training-project/users/internal/usecase/output"
)

func TestRegisterService_Register(t *testing.T) {
	t.Parallel()

	username := "testuser"
	password := "password123"
	userID := int64(100)

	reqInput := &input.RegisterInput{
		Username: username,
		Password: password,
	}

	userEntity := &entity.User{
		ID:       entity.UserID(userID),
		Username: username,
	}

	type prepareFields struct {
		mockGateway *mock.MockUserCommandsGateway
	}

	type args struct {
		ctx context.Context
		req *input.RegisterInput
	}

	type testcase struct {
		prepare  func(f *prepareFields)
		args     args
		expected *output.RegisterOutput
		wantErr  bool
	}

	tests := map[string]testcase{
		"Success: User registered": {
			prepare: func(f *prepareFields) {
				f.mockGateway.EXPECT().
					Register(gomock.Any(), username, password).
					Return(userEntity, nil).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				req: reqInput,
			},
			expected: &output.RegisterOutput{
				UserID:   userID,
				Username: username,
			},
			wantErr:  false,
		},
		"Error: Register failed": {
			prepare: func(f *prepareFields) {
				f.mockGateway.EXPECT().
					Register(gomock.Any(), username, password).
					Return(nil, errors.New("username exists")).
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

			sut := NewUserRegisterService(f.mockGateway)

			res, err := sut.Register(tt.args.ctx, tt.args.req)

			if (err != nil) != tt.wantErr {
				t.Errorf("RegisterService.Register() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if diff := cmp.Diff(tt.expected, res); diff != "" {
				t.Errorf("RegisterService.Register() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
