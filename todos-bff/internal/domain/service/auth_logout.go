package service

import (
	"context"

	"github.com/nhoainam/training-project/todos-bff/internal/domain/gateway"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase/input"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase/output"
)

type authLogoutService struct {
	userServiceCommandsGateway gateway.UserServiceCommandsGateway
}

func NewAuthLogoutService(userServiceCommandsGateway gateway.UserServiceCommandsGateway) usecase.AuthLogout {
	return &authLogoutService{userServiceCommandsGateway: userServiceCommandsGateway}
}

func (s *authLogoutService) Logout(ctx context.Context, in *input.LogoutInput) (*output.LogoutOutput, error) {
	if err := s.userServiceCommandsGateway.Logout(ctx, in.UserID); err != nil {
		return nil, err
	}

	return &output.LogoutOutput{}, nil
}
