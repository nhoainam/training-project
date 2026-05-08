package service

import (
	"context"

	"github.com/nhoainam/training-project/todos-bff/internal/apperrors"
	"github.com/nhoainam/training-project/todos-bff/internal/domain/gateway"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase/input"
	"github.com/nhoainam/training-project/todos-bff/internal/usecase/output"
)

func NewAuthLoginService(userServiceQueriesGateway gateway.UserServiceQueriesGateway) usecase.AuthLogin {
	return &authLoginService{userServiceQueriesGateway: userServiceQueriesGateway}
}

type authLoginService struct {
	userServiceQueriesGateway gateway.UserServiceQueriesGateway
}

func (s *authLoginService) Login(ctx context.Context, in *input.LoginInput) (*output.LoginOutput, error) {
	user, accessToken, err := s.userServiceQueriesGateway.Login(ctx, in.Username, in.Password)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, apperrors.NewInternal("login response user is nil", nil)
	}

	return &output.LoginOutput{
		User:        user,
		AccessToken: accessToken,
	}, nil
}
