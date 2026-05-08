package handler

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/nhoainam/training-project/users/internal/usecase/input"
	userv1 "github.com/nhoainam/training-project/users/proto/user/v1"
)

func (s *server) GetUser(ctx context.Context, req *userv1.GetUserRequest) (*userv1.GetUserResponse, error) {
	in := &input.BatchGetUsersInput{
		IDs: []int64{req.GetId()},
	}

	out, err := s.getter.BatchGetUsers(ctx, in)
	if err != nil {
		return nil, err
	}

	if len(out.Users) == 0 {
		return nil, status.Errorf(codes.NotFound, "user not found")
	}

	u := out.Users[0]
	return &userv1.GetUserResponse{
		User: &userv1.User{
			Id:       u.ID,
			Username: u.Username,
		},
	}, nil
}
