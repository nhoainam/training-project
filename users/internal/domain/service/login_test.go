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
	mock_usecase "github.com/nhoainam/training-project/users/internal/usecase/mock"
	"github.com/nhoainam/training-project/users/internal/usecase/output"
)

func TestLoginService_Login(t *testing.T) {
	t.Parallel()

	username := "testuser"
	password := "password123"
	userID := int64(100)
	accessToken := "mock.access.token"

	reqInput := &input.LoginInput{
		Username: username,
		Password: password,
	}

	userEntity := &entity.User{
		ID:       entity.UserID(userID),
		Username: username,
	}

	type prepareFields struct {
		mockGateway  *mock.MockUserQueriesGateway
		mockTokenGen *mock_usecase.MockTokenGenerator
	}

	type args struct {
		ctx context.Context
		req *input.LoginInput
	}

	type testcase struct {
		prepare  func(f *prepareFields)
		args     args
		expected *output.LoginOutput
		wantErr  bool
	}

	tests := map[string]testcase{
		"Success: User logged in": {
			prepare: func(f *prepareFields) {
				f.mockGateway.EXPECT().
					Login(gomock.Any(), username, password).
					Return(userEntity, nil).
					Times(1)
				f.mockTokenGen.EXPECT().
					GenerateToken(userID, username).
					Return(accessToken, nil).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				req: reqInput,
			},
			expected: &output.LoginOutput{
				UserID:      userID,
				Username:    username,
				AccessToken: accessToken,
			},
			wantErr: false,
		},
		"Error: Login failed": {
			prepare: func(f *prepareFields) {
				f.mockGateway.EXPECT().
					Login(gomock.Any(), username, password).
					Return(nil, errors.New("invalid credentials")).
					Times(1)
			},
			args: args{
				ctx: context.Background(),
				req: reqInput,
			},
			expected: nil,
			wantErr:  true,
		},
		"Error: Token generation failed": {
			prepare: func(f *prepareFields) {
				f.mockGateway.EXPECT().
					Login(gomock.Any(), username, password).
					Return(userEntity, nil).
					Times(1)
				f.mockTokenGen.EXPECT().
					GenerateToken(userID, username).
					Return("", errors.New("token error")).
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
				mockGateway:  mock.NewMockUserQueriesGateway(ctrl),
				mockTokenGen: mock_usecase.NewMockTokenGenerator(ctrl),
			}

			if tt.prepare != nil {
				tt.prepare(f)
			}

			sut := NewLoginService(f.mockGateway, f.mockTokenGen)

			res, err := sut.Login(tt.args.ctx, tt.args.req)

			if (err != nil) != tt.wantErr {
				t.Errorf("LoginService.Login() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if diff := cmp.Diff(tt.expected, res); diff != "" {
				t.Errorf("LoginService.Login() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
