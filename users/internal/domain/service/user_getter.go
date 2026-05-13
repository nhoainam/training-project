package service

import (
	"context"

	"github.com/nhoainam/training-project/users/internal/domain/gateway"
	"github.com/nhoainam/training-project/users/internal/usecase"
	"github.com/nhoainam/training-project/users/internal/usecase/input"
	"github.com/nhoainam/training-project/users/internal/usecase/output"
)

type userGetter struct {
	authGateway gateway.UserQueriesGateway
}

func NewUserGetter(authGateway gateway.UserQueriesGateway) usecase.UserGetter {
	return &userGetter{
		authGateway: authGateway,
	}
}

func (g *userGetter) BatchGetUsers(ctx context.Context, in *input.BatchGetUsersInput) (*output.BatchGetUsersOutput, error) {
	users, err := g.authGateway.BatchGetUsers(ctx, in.IDs)
	if err != nil {
		return nil, err
	}

	out := &output.BatchGetUsersOutput{
		Users: make([]*output.UserOutput, len(users)),
	}

	for i, u := range users {
		out.Users[i] = &output.UserOutput{
			ID:       u.ID.Int64(),
			Username: u.Username,
		}
	}

	return out, nil
}
