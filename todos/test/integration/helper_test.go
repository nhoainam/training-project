package integration_test

import (
	"context"
	"net"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"
	"gorm.io/gorm"

	"github.com/nhoainam/training-project/todos/internal/handler/grpc/interceptor"
	"github.com/nhoainam/training-project/todos/internal/testutil"
	todov1 "github.com/nhoainam/training-project/todos/proto/todo/v1"
	"github.com/nhoainam/training-project/todos/test/registry"
)

const bufSize = 1024 * 1024

// newTestServer wires up a real gRPC server backed by real service and datastore
// implementations connected to the provided database.
func newTestServer(t *testing.T, db *gorm.DB) (todov1.TodosServiceClient, func()) {
	t.Helper()

	lis := bufconn.Listen(bufSize)

	s, serverCleanup, err := registry.InitializeTestServer(db)
	require.NoError(t, err)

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
		if serverCleanup != nil {
			serverCleanup()
		}
	}

	return todov1.NewTodosServiceClient(conn), closer
}

// newTestServerWithDB initialises a fresh test database (with fixtures loaded)
// and returns a client connected to a real gRPC server backed by that database.
// Database cleanup is registered via t.Cleanup automatically by testutil.InitDB.
func newTestServerWithDB(t *testing.T) (todov1.TodosServiceClient, func()) {
	t.Helper()
	db, _ := testutil.InitDB(t)
	return newTestServer(t, db)
}

func authCtx(userID string) context.Context {
	return metadata.NewOutgoingContext(
		context.Background(),
		metadata.Pairs(interceptor.AuthenticatedUserIDHeader, userID),
	)
}
