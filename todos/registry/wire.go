//go:build wireinject

package registry

import (
	"github.com/google/wire"
	grpclib "google.golang.org/grpc"

	"github.com/nhoainam/training-project/todos/internal/config"
	"github.com/nhoainam/training-project/todos/internal/domain/service"
	"github.com/nhoainam/training-project/todos/internal/handler"
	grpcserver "github.com/nhoainam/training-project/todos/internal/handler/grpc"
	"github.com/nhoainam/training-project/todos/internal/handler/grpc/interceptor"
	"github.com/nhoainam/training-project/todos/internal/infrastructure/datastore"
	gorm_app "github.com/nhoainam/training-project/todos/internal/infrastructure/gorm"
)

// Phase 2: Wire dependency injection (providers, WireSets, injector). See resources/phase-02-database-di.md

// InitializeServer builds and returns a fully wired *grpc.Server.
// Wire generates the implementation of this function in wire_gen.go.
func InitializeServer(cfg *config.Config) (*grpclib.Server, func(), error) {
	wire.Build(
		// Infrastructure
		gorm_app.Open,
		datastore.NewTodoReader,
		datastore.NewTodoWriter,
		datastore.NewBinder,

		// Services (use-case implementations)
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
