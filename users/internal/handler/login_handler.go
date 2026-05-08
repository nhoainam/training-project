package handler

import (
	"context"

	"github.com/nhoainam/training-project/users/internal/usecase/input"
	userv1 "github.com/nhoainam/training-project/users/proto/user/v1"
)

func (s *server) Login(ctx context.Context, req *userv1.LoginRequest) (*userv1.LoginResponse, error) {
	in := &input.LoginInput{
		Username: req.GetUsername(),
		Password: req.GetPassword(),
	}
	if err := s.validator.Struct(in); err != nil {
		return nil, err
	}

	out, err := s.login.Login(ctx, in)
	if err != nil {
		return nil, err
	}

	return &userv1.LoginResponse{
		User: &userv1.User{
			Id:       out.UserID,
			Username: out.Username,
		},
		AccessToken: out.AccessToken,
	}, nil
}
