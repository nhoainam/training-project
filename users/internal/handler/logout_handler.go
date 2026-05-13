package handler

import (
	"context"

	"github.com/nhoainam/training-project/users/internal/usecase/input"
	userv1 "github.com/nhoainam/training-project/users/proto/user/v1"
)

func (s *server) Logout(ctx context.Context, req *userv1.LogoutRequest) (*userv1.LogoutResponse, error) {
	in := &input.LogoutInput{
		UserID: req.GetUserId(),
	}

	if _, err := s.logout.Logout(ctx, in); err != nil {
		return nil, err
	}

	return &userv1.LogoutResponse{}, nil
}
