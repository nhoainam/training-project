package handler_test

import (
	"context"
	"net"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"

	"github.com/nhoainam/training-project/users/internal/handler"
	"github.com/nhoainam/training-project/users/internal/handler/grpc/interceptor"
	"github.com/nhoainam/training-project/users/internal/usecase/mock"
	"github.com/nhoainam/training-project/users/internal/usecase/output"
	userv1 "github.com/nhoainam/training-project/users/proto/user/v1"
)

const bufSize = 1024 * 1024

var lis *bufconn.Listener

func setupUsersServer(t *testing.T, ctrl *gomock.Controller) (
	client userv1.UserServiceClient,
	mLogin *mock.MockUserLogin,
	mLogout *mock.MockUserLogout,
	mRegister *mock.MockUserRegister,
	mGetter *mock.MockUserGetter,
	closer func(),
) {
	lis = bufconn.Listen(bufSize)

	mockLogin := mock.NewMockUserLogin(ctrl)
	mockLogout := mock.NewMockUserLogout(ctrl)
	mockRegister := mock.NewMockUserRegister(ctrl)
	mockGetter := mock.NewMockUserGetter(ctrl)
	v := validator.New()

	h := handler.NewServer(mockLogin, mockLogout, mockRegister, mockGetter, v)

	// In users, we don't have an auth interceptor, only a DB interceptor.
	// Since we are mocking usecases, the DB interceptor is not strictly needed for business logic
	// but we'll include it for structural completeness.
	dbInt := interceptor.NewDBInterceptor(nil)

	s := grpc.NewServer(
		grpc.UnaryInterceptor(dbInt.Unary()),
	)
	userv1.RegisterUserServiceServer(s, h)

	go func() {
		if err := s.Serve(lis); err != nil {
			t.Errorf("Server exited with error: %v", err)
		}
	}()

	conn, err := grpc.DialContext(context.Background(), "bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return lis.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)

	client = userv1.NewUserServiceClient(conn)

	closer = func() {
		conn.Close()
		s.Stop()
	}

	return client, mockLogin, mockLogout, mockRegister, mockGetter, closer
}

func TestAuthHandler_Integration(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	client, mockLogin, mockLogout, mockRegister, _, closer := setupUsersServer(t, ctrl)
	defer closer()

	t.Run("Success: Register through gRPC stack", func(t *testing.T) {
		username := "testuser"
		password := "password123"

		mockRegister.EXPECT().
			Register(gomock.Any(), gomock.Any()).
			Return(&output.RegisterOutput{
				UserID:   100,
				Username: username,
			}, nil).
			Times(1)

		resp, err := client.Register(context.Background(), &userv1.RegisterRequest{
			Username: username,
			Password: password,
		})

		require.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, username, resp.User.Username)
		assert.Equal(t, int64(100), resp.User.Id)
	})

	t.Run("Success: Login through gRPC stack", func(t *testing.T) {
		username := "testuser"
		password := "password123"

		mockLogin.EXPECT().
			Login(gomock.Any(), gomock.Any()).
			Return(&output.LoginOutput{
				UserID:      100,
				Username:    username,
				AccessToken: "mock.token",
			}, nil).
			Times(1)

		resp, err := client.Login(context.Background(), &userv1.LoginRequest{
			Username: username,
			Password: password,
		})

		require.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, "mock.token", resp.AccessToken)
	})

	t.Run("Success: Logout through gRPC stack", func(t *testing.T) {
		mockLogout.EXPECT().
			Logout(gomock.Any(), gomock.Any()).
			Return(&output.LogoutOutput{}, nil).
			Times(1)

		resp, err := client.Logout(context.Background(), &userv1.LogoutRequest{
			UserId: 100,
		})

		require.NoError(t, err)
		assert.NotNil(t, resp)
	})
}
