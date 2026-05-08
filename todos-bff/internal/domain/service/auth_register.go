package service

import (
	"context"

	"github.com/nhoainam/training-project/todos-bff/internal/apperrors"
	"github.com/nhoainam/training-project/todos-bff/internal/domain/gateway"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase/input"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase/output"
)

type authRegisterService struct {
	userServiceCommandsGateway gateway.UserServiceCommandsGateway
}

func NewAuthRegisterService(userServiceCommandsGateway gateway.UserServiceCommandsGateway) usecase.AuthRegister {
	return &authRegisterService{userServiceCommandsGateway: userServiceCommandsGateway}
}

func (s *authRegisterService) Register(ctx context.Context, in *input.RegisterInput) (*output.RegisterOutput, error) {
	user, err := s.userServiceCommandsGateway.Register(ctx, in.Username, in.Password)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, apperrors.NewInternal("register response user is nil", nil)
	}

	return &output.RegisterOutput{User: user}, nil
}
