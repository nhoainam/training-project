package integration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	userv1 "github.com/nhoainam/training-project/users/proto/user/v1"
)

func TestLogout(t *testing.T) {
	t.Parallel()

	client, closer := newTestServerWithDB(t)
	defer closer()

	const nonExistentUserID int64 = 9999

	testCases := map[string]struct {
		ctx     context.Context
		args    *userv1.LogoutRequest
		wantErr bool
	}{
		"success: valid user id logs out successfully": {
			ctx:  context.Background(),
			args: &userv1.LogoutRequest{UserId: 1},
		},
		"success: logs out user with different id": {
			ctx:  context.Background(),
			args: &userv1.LogoutRequest{UserId: 2},
		},
		"success: logout with non-existent user id does not error": {
			// Real datastore implementation currently returns nil regardless of user ID
			ctx:  context.Background(),
			args: &userv1.LogoutRequest{UserId: nonExistentUserID},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			resp, err := client.Logout(tc.ctx, tc.args)

			if tc.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.NotNil(t, resp)
		})
	}
}
