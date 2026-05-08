package integration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	userv1 "github.com/nhoainam/training-project/users/proto/user/v1"
)

func TestLogin(t *testing.T) {
	t.Parallel()

	client, closer := newTestServerWithDB(t)
	defer closer()

	testCases := map[string]struct {
		ctx      context.Context
		args     *userv1.LoginRequest
		expected *userv1.LoginResponse
		wantErr  bool
	}{
		"success: valid credentials return user and token": {
			ctx:  context.Background(),
			args: &userv1.LoginRequest{Username: "alice", Password: "password123"},
			expected: &userv1.LoginResponse{
				User: &userv1.User{Id: 1, Username: "alice"},
				// AccessToken changes due to jwt generation, we will just assert it's not empty
			},
		},
		"error: wrong password returns error from usecase": {
			ctx:     context.Background(),
			args:    &userv1.LoginRequest{Username: "alice", Password: "wrongpass"},
			wantErr: true,
		},
		"error: non-existent user returns error from usecase": {
			ctx:     context.Background(),
			args:    &userv1.LoginRequest{Username: "nobody", Password: "pass123"},
			wantErr: true,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			resp, err := client.Login(tc.ctx, tc.args)

			if tc.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, resp)
			assert.NotEmpty(t, resp.AccessToken)
			assert.Equal(t, tc.expected.User.Username, resp.User.Username)
			assert.Equal(t, tc.expected.User.Id, resp.User.Id)
		})
	}
}
