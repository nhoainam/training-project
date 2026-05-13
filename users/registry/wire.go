//go:build wireinject

package registry

import (
	"github.com/google/wire"
	grpclib "google.golang.org/grpc"

	"github.com/nhoainam/training-project/users/internal/config"
	"github.com/nhoainam/training-project/users/internal/domain/service"
	"github.com/nhoainam/training-project/users/internal/handler"
	grpcserver "github.com/nhoainam/training-project/users/internal/handler/grpc"
	"github.com/nhoainam/training-project/users/internal/infra/datastore"
	gorm_app "github.com/nhoainam/training-project/users/internal/infra/gorm"
)

func InitializeServer(cfg *config.Config) (*grpclib.Server, func(), error) {
	wire.Build(
		// Infrastructure
		datastore.WireSet, // NewUserReader (datastore.UserReader)
		gorm_app.WireSet,  // Open (*gorm.DB)

		// Services (use-case implementations)
		service.WireSet, // NewUserService (*service.UserService)

		// Handler
		handler.WireSet,

		// gRPC server
		grpcserver.WireSet, // NewServer (*grpc.Server)
	)
	return nil, nil, nil
}
