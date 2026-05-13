package service

import (
	"context"

	"github.com/nhoainam/training-project/users/internal/domain/gateway"
	"github.com/nhoainam/training-project/users/internal/usecase"
	"github.com/nhoainam/training-project/users/internal/usecase/input"
	"github.com/nhoainam/training-project/users/internal/usecase/output"
)

type userRegister struct {
	gateway gateway.UserCommandsGateway
}

func NewUserRegisterService(gateway gateway.UserCommandsGateway) usecase.UserRegister {
	return &userRegister{gateway: gateway}
}

func (s *userRegister) Register(ctx context.Context, input *input.RegisterInput) (*output.RegisterOutput, error) {
	user, err := s.gateway.Register(ctx, input.Username, input.Password)
	if err != nil {
		return nil, err
	}

	return &output.RegisterOutput{
		UserID:   user.ID.Int64(),
		Username: user.Username,
	}, nil
}
