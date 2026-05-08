package integration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	userv1 "github.com/nhoainam/training-project/users/proto/user/v1"
)

func TestGetUser(t *testing.T) {
	t.Parallel()

	client, closer := newTestServerWithDB(t)
	defer closer()

	const nonExistentUserID int64 = 9999

	testCases := map[string]struct {
		ctx      context.Context
		args     *userv1.GetUserRequest
		expected *userv1.GetUserResponse
		wantErr  bool
	}{
		"success: existing user is returned": {
			ctx:  context.Background(),
			args: &userv1.GetUserRequest{Id: 1},
			expected: &userv1.GetUserResponse{
				User: &userv1.User{Id: 1, Username: "alice"},
			},
		},
		"error: user not found returns not found": {
			ctx:     context.Background(),
			args:    &userv1.GetUserRequest{Id: nonExistentUserID},
			wantErr: true,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			resp, err := client.GetUser(tc.ctx, tc.args)

			if tc.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, resp)
			assert.Equal(t, tc.expected.User.Id, resp.User.Id)
			assert.Equal(t, tc.expected.User.Username, resp.User.Username)
		})
	}
}
