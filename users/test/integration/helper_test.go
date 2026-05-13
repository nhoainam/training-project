package integration_test

import (
	"context"
	"net"
	"os"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"gorm.io/gorm"

	"github.com/nhoainam/training-project/users/internal/domain/service"
	"github.com/nhoainam/training-project/users/internal/handler"
	"github.com/nhoainam/training-project/users/internal/handler/grpc/interceptor"
	"github.com/nhoainam/training-project/users/internal/infra/datastore"
	"github.com/nhoainam/training-project/users/internal/testutil"
	userv1 "github.com/nhoainam/training-project/users/proto/user/v1"
)

const bufSize = 1024 * 1024

// newTestServer wires up a real gRPC server backed by real service and datastore
// implementations connected to the provided database.
func newTestServer(t *testing.T, db *gorm.DB) (userv1.UserServiceClient, func()) {
	t.Helper()

	lis := bufconn.Listen(bufSize)

	reader := datastore.NewUserReader()
	writer := datastore.NewUserWriter()

	os.Setenv("JWT_SECRET", "test-secret")
	tokenGen, err := service.NewTokenGeneratorService()
	require.NoError(t, err)

	h := handler.NewServer(
		service.NewLoginService(reader, tokenGen),
		service.NewUserLogoutService(writer),
		service.NewUserRegisterService(writer),
		service.NewUserGetter(reader),
		validator.New(),
	)

	s := grpc.NewServer(
		grpc.UnaryInterceptor(interceptor.NewDBInterceptor(db).Unary()),
	)
	userv1.RegisterUserServiceServer(s, h)

	go func() {
		if err := s.Serve(lis); err != nil && err != grpc.ErrServerStopped {
		}
	}()

	conn, err := grpc.DialContext(
		context.Background(), "bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return lis.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)

	closer := func() {
		conn.Close()
		s.Stop()
	}

	return userv1.NewUserServiceClient(conn), closer
}

// newTestServerWithDB initialises a fresh test database (with fixtures loaded)
// and returns a client connected to a real gRPC server backed by that database.
func newTestServerWithDB(t *testing.T) (userv1.UserServiceClient, func()) {
	t.Helper()
	db, _ := testutil.InitDB(t)
	return newTestServer(t, db)
}
