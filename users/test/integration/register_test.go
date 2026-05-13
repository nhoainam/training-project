package integration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	userv1 "github.com/nhoainam/training-project/users/proto/user/v1"
)

func TestRegister(t *testing.T) {
	t.Parallel()

	client, closer := newTestServerWithDB(t)
	defer closer()

	testCases := map[string]struct {
		ctx      context.Context
		args     *userv1.RegisterRequest
		expected *userv1.RegisterResponse
		wantErr  bool
	}{
		"success: valid username and password registers user": {
			ctx:  context.Background(),
			args: &userv1.RegisterRequest{Username: "newuser1", Password: "password123"},
			expected: &userv1.RegisterResponse{
				User: &userv1.User{Username: "newuser1"},
			},
		},
		"success: registers user with minimum valid username length": {
			ctx:  context.Background(),
			args: &userv1.RegisterRequest{Username: "min", Password: "password123"},
			expected: &userv1.RegisterResponse{
				User: &userv1.User{Username: "min"},
			},
		},
		"error: username too short fails validation": {
			ctx:     context.Background(),
			args:    &userv1.RegisterRequest{Username: "ab", Password: "password1"},
			wantErr: true,
		},
		"error: password too short fails validation": {
			ctx:     context.Background(),
			args:    &userv1.RegisterRequest{Username: "validuser", Password: "123"},
			wantErr: true,
		},
		"error: empty username fails validation": {
			ctx:     context.Background(),
			args:    &userv1.RegisterRequest{Username: "", Password: "password1"},
			wantErr: true,
		},
		"error: empty password fails validation": {
			ctx:     context.Background(),
			args:    &userv1.RegisterRequest{Username: "validuser", Password: ""},
			wantErr: true,
		},
		"error: username already taken returns error from usecase": {
			ctx:     context.Background(),
			args:    &userv1.RegisterRequest{Username: "alice", Password: "newpassword123"},
			wantErr: true,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			resp, err := client.Register(tc.ctx, tc.args)

			if tc.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, resp)
			assert.Equal(t, tc.expected.User.Username, resp.User.Username)
			assert.NotZero(t, resp.User.Id)
		})
	}
}
