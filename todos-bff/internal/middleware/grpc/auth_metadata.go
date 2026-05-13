package grpc_middleware

import (
	"context"
	"strconv"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	http_middleware "github.com/nhoainam/training-project/todos-bff/internal/middleware/http"
)

const AuthenticatedUserIDHeader = "x-authenticated-user-id"

func NewAuthMetadataUnaryClientInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req any, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		userID, ok := http_middleware.UserIDFromContext(ctx)
		if ok {
			ctx = metadata.AppendToOutgoingContext(ctx, AuthenticatedUserIDHeader, strconv.FormatInt(userID, 10))
		}

		return invoker(ctx, method, req, reply, cc, opts...)
	}
}
