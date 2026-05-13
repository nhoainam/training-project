package grpc_client

import (
	"context"

	"github.com/nhoainam/training-project/todos-bff/internal/apperrors"
	"github.com/nhoainam/training-project/todos-bff/internal/domain/entity"
	"github.com/nhoainam/training-project/todos-bff/internal/domain/gateway"
	userv1 "github.com/nhoainam/training-project/users/proto/user/v1"
)

type UserQueriesClient struct {
	client userv1.UserServiceClient
}

func NewUserQueriesClient(client userv1.UserServiceClient) gateway.UserServiceQueriesGateway {
	return &UserQueriesClient{client: client}
}

func (c *UserQueriesClient) Login(ctx context.Context, username, password string) (*entity.User, string, error) {
	resp, err := c.client.Login(ctx, &userv1.LoginRequest{
		Username: username,
		Password: password,
	})
	if err != nil {
		return nil, "", apperrors.GrpcStatusToAppError(err)
	}

	user := resp.GetUser()
	if user == nil {
		return nil, "", apperrors.NewInternal("login response user is nil", nil)
	}

	return &entity.User{
		ID:       entity.UserID(user.GetId()),
		Username: user.GetUsername(),
	}, resp.GetAccessToken(), nil
}

func (c *UserQueriesClient) BatchGetUsers(ctx context.Context, ids []int64) ([]*entity.User, error) {
	resp, err := c.client.BatchGetUsers(ctx, &userv1.BatchGetUsersRequest{Ids: ids})
	if err != nil {
		return nil, apperrors.GrpcStatusToAppError(err)
	}

	result := make([]*entity.User, len(resp.GetUsers()))
	for i, u := range resp.GetUsers() {
		result[i] = &entity.User{
			ID:       entity.UserID(u.GetId()),
			Username: u.GetUsername(),
		}
	}

	return result, nil
}
