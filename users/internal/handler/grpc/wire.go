package grpc

import (
	"github.com/google/wire"

	"github.com/nhoainam/training-project/users/internal/handler/grpc/interceptor"
)

var WireSet = wire.NewSet(NewServer, interceptor.NewDBInterceptor)
