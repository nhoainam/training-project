//go:build wireinject

package registry

import (
	"github.com/google/wire"
	grpclib "google.golang.org/grpc"
	"gorm.io/gorm"

	"github.com/nhoainam/training-project/todos/internal/domain/service"
	"github.com/nhoainam/training-project/todos/internal/handler"
	grpcserver "github.com/nhoainam/training-project/todos/internal/handler/grpc"
	"github.com/nhoainam/training-project/todos/internal/handler/grpc/interceptor"
	"github.com/nhoainam/training-project/todos/internal/infrastructure/datastore"
)

// InitializeTestServer builds and returns a wired *grpc.Server for integration tests.
func InitializeTestServer(db *gorm.DB) (*grpclib.Server, func(), error) {
	wire.Build(
		// Infrastructure
		datastore.NewTodoReader,
		datastore.NewTodoWriter,
		datastore.NewBinder,

		// Services
		service.NewTodoGetter,
		service.NewTodoUpdater,
		service.NewTodoLister,
		service.NewTodoCreator,
		service.NewTodoDeleter,

		// Handler
		handler.NewServer,
		handler.NewValidator,

		// gRPC server
		grpcserver.NewServer,
		interceptor.NewAuthInterceptor,
		interceptor.NewDBInterceptor,
	)
	return nil, nil, nil
}
