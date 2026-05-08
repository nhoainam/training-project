package gateway

import (
	"context"

	"github.com/nhoainam/training-project/users/internal/domain/entity"
)

//go:generate go run go.uber.org/mock/mockgen@latest -destination=mock/user_queries_mock.go -package=mock -source=user_queries.go

type UserQueriesGateway interface {
	Login(ctx context.Context, username, password string) (*entity.User, error)
	BatchGetUsers(ctx context.Context, ids []int64) ([]*entity.User, error)
}
