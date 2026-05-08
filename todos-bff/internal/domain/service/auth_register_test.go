package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"go.uber.org/mock/gomock"

	"github.com/nhoainam/training-project/todos-bff/internal/domain/entity"
	"github.com/nhoainam/training-project/todos-bff/internal/domain/gateway/mock"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase/input"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase/output"
)

func TestAuthRegisterService_Register(t *testing.T) {
	t.Parallel()

	username := "testuser"
	password := "password123"

	userEntity := &entity.User{
		ID:       100,
		Username: username,
	}

	type fields struct {
		mockGateway *mock.MockUserServiceCommandsGateway
	}

	type args struct {
		ctx context.Context
		in  *input.RegisterInput
	}

	type testcase struct {
		prepare  func(f *fields)
		args     args
		expected *output.RegisterOutput
		wantErr  bool
	}

	tests := map[string]testcase{
		"Success": {
			prepare: func(f *fields) {
				f.mockGateway.EXPECT().
					Register(gomock.Any(), username, password).
					Return(userEntity, nil).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				in: &input.RegisterInput{
					Username: username,
					Password: password,
				},
			},
			expected: &output.RegisterOutput{
				User: userEntity,
			},
			wantErr: false,
		},
		"Error: Gateway error": {
			prepare: func(f *fields) {
				f.mockGateway.EXPECT().
					Register(gomock.Any(), username, password).
					Return(nil, errors.New("register failed")).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				in: &input.RegisterInput{
					Username: username,
					Password: password,
				},
			},
			expected: nil,
			wantErr:  true,
		},
		"Error: User nil": {
			prepare: func(f *fields) {
				f.mockGateway.EXPECT().
					Register(gomock.Any(), username, password).
					Return(nil, nil).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				in: &input.RegisterInput{
					Username: username,
					Password: password,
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

			sut := NewAuthRegisterService(f.mockGateway)

			res, err := sut.Register(tt.args.ctx, tt.args.in)

			if (err != nil) != tt.wantErr {
				t.Errorf("AuthRegisterService.Register() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if diff := cmp.Diff(tt.expected, res, cmpopts.IgnoreUnexported(entity.User{})); diff != "" {
				t.Errorf("AuthRegisterService.Register() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
