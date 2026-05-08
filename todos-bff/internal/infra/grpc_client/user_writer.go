package grpc_client

import (
	"context"

	"github.com/nhoainam/training-project/todos-bff/internal/apperrors"
	"github.com/nhoainam/training-project/todos-bff/internal/domain/entity"
	"github.com/nhoainam/training-project/todos-bff/internal/domain/gateway"
	userv1 "github.com/nhoainam/training-project/users/proto/user/v1"
)

type UserCommandsClient struct {
	client userv1.UserServiceClient
}

func NewUserCommandsClient(client userv1.UserServiceClient) gateway.UserServiceCommandsGateway {
	return &UserCommandsClient{client: client}
}

func (c *UserCommandsClient) Logout(ctx context.Context, userID int64) error {
	_, err := c.client.Logout(ctx, &userv1.LogoutRequest{UserId: userID})
	if err != nil {
		return apperrors.GrpcStatusToAppError(err)
	}

	return nil
}

func (c *UserCommandsClient) Register(ctx context.Context, username, password string) (*entity.User, error) {
	resp, err := c.client.Register(ctx, &userv1.RegisterRequest{
		Username: username,
		Password: password,
	})
	if err != nil {
		return nil, apperrors.GrpcStatusToAppError(err)
	}

	user := resp.GetUser()
	if user == nil {
		return nil, apperrors.NewInternal("register response user is nil", nil)
	}

	return &entity.User{
		ID:       entity.UserID(user.GetId()),
		Username: user.GetUsername(),
	}, nil
}
