package grpc

import (
	grpclib "google.golang.org/grpc"

	"github.com/nhoainam/training-project/users/internal/handler/grpc/interceptor"
	userv1 "github.com/nhoainam/training-project/users/proto/user/v1"
)

func NewServer(userService userv1.UserServiceServer, dbInterceptor *interceptor.DBInterceptor) (*grpclib.Server, func(), error) {
	server := grpclib.NewServer(
		grpclib.ChainUnaryInterceptor(
			dbInterceptor.Unary(), // Inject DB into every request context
		),
	)

	userv1.RegisterUserServiceServer(server, userService)

	cleanup := func() {
	}

	return server, cleanup, nil
}
