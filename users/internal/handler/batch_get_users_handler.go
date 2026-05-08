package handler

import (
	"context"

	"github.com/nhoainam/training-project/users/internal/usecase/input"
	userv1 "github.com/nhoainam/training-project/users/proto/user/v1"
)

func (s *server) BatchGetUsers(ctx context.Context, req *userv1.BatchGetUsersRequest) (*userv1.BatchGetUsersResponse, error) {
	in := &input.BatchGetUsersInput{
		IDs: req.GetIds(),
	}

	out, err := s.getter.BatchGetUsers(ctx, in)
	if err != nil {
		return nil, err
	}

	users := make([]*userv1.User, len(out.Users))
	for i, u := range out.Users {
		users[i] = &userv1.User{
			Id:       u.ID,
			Username: u.Username,
		}
	}

	return &userv1.BatchGetUsersResponse{
		Users: users,
	}, nil
}
