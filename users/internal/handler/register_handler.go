package handler

import (
	"context"

	"github.com/nhoainam/training-project/users/internal/usecase/input"
	userv1 "github.com/nhoainam/training-project/users/proto/user/v1"
)

func (s *server) Register(ctx context.Context, req *userv1.RegisterRequest) (*userv1.RegisterResponse, error) {
	in := &input.RegisterInput{
		Username: req.GetUsername(),
		Password: req.GetPassword(),
	}
	if err := s.validator.Struct(in); err != nil {
		return nil, err
	}

	out, err := s.register.Register(ctx, in)
	if err != nil {
		return nil, err
	}

	return &userv1.RegisterResponse{
		User: &userv1.User{
			Id:       out.UserID,
			Username: out.Username,
		},
	}, nil
}
