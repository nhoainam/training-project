package gateway

import (
	"context"

	"github.com/nhoainam/training-project/users/internal/domain/entity"
)

//go:generate go run go.uber.org/mock/mockgen@latest -destination=mock/user_commands_mock.go -package=mock -source=user_commands.go

type UserCommandsGateway interface {
	Logout(ctx context.Context, userID int64) error
	Register(ctx context.Context, username, password string) (*entity.User, error)
}
