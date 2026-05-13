package service

import (
	"context"

	"github.com/nhoainam/training-project/users/internal/domain/gateway"
	"github.com/nhoainam/training-project/users/internal/usecase"
	"github.com/nhoainam/training-project/users/internal/usecase/input"
	"github.com/nhoainam/training-project/users/internal/usecase/output"
)

type userLogout struct {
	gateway gateway.UserCommandsGateway
}

func NewUserLogoutService(gateway gateway.UserCommandsGateway) usecase.UserLogout {
	return &userLogout{gateway: gateway}
}

func (s *userLogout) Logout(ctx context.Context, input *input.LogoutInput) (*output.LogoutOutput, error) {
	if err := s.gateway.Logout(ctx, input.UserID); err != nil {
		return nil, err
	}

	return &output.LogoutOutput{}, nil
}
