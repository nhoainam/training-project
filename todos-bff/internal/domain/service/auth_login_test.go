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

func TestAuthLoginService_Login(t *testing.T) {
	t.Parallel()

	username := "testuser"
	password := "password123"
	accessToken := "mock.token"

	userEntity := &entity.User{
		ID:       100,
		Username: username,
	}

	type fields struct {
		mockGateway *mock.MockUserServiceQueriesGateway
	}

	type args struct {
		ctx context.Context
		in  *input.LoginInput
	}

	type testcase struct {
		prepare  func(f *fields)
		args     args
		expected *output.LoginOutput
		wantErr  bool
	}

	tests := map[string]testcase{
		"Success": {
			prepare: func(f *fields) {
				f.mockGateway.EXPECT().
					Login(gomock.Any(), username, password).
					Return(userEntity, accessToken, nil).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				in: &input.LoginInput{
					Username: username,
					Password: password,
				},
			},
			expected: &output.LoginOutput{
				User:        userEntity,
				AccessToken: accessToken,
			},
			wantErr: false,
		},
		"Error: Gateway error": {
			prepare: func(f *fields) {
				f.mockGateway.EXPECT().
					Login(gomock.Any(), username, password).
					Return(nil, "", errors.New("auth failed")).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				in: &input.LoginInput{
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
					Login(gomock.Any(), username, password).
					Return(nil, accessToken, nil).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				in: &input.LoginInput{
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
				mockGateway: mock.NewMockUserServiceQueriesGateway(ctrl),
			}

			if tt.prepare != nil {
				tt.prepare(f)
			}

			sut := NewAuthLoginService(f.mockGateway)

			res, err := sut.Login(tt.args.ctx, tt.args.in)

			if (err != nil) != tt.wantErr {
				t.Errorf("AuthLoginService.Login() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if diff := cmp.Diff(tt.expected, res, cmpopts.IgnoreUnexported(entity.User{})); diff != "" {
				t.Errorf("AuthLoginService.Login() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
