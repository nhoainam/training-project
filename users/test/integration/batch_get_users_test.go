package integration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	userv1 "github.com/nhoainam/training-project/users/proto/user/v1"
)

func TestBatchGetUsers(t *testing.T) {
	t.Parallel()

	client, closer := newTestServerWithDB(t)
	defer closer()

	const nonExistentUserID int64 = 9999

	testCases := map[string]struct {
		ctx      context.Context
		args     *userv1.BatchGetUsersRequest
		expected *userv1.BatchGetUsersResponse
		wantErr  bool
	}{
		"success: returns multiple users": {
			ctx:  context.Background(),
			args: &userv1.BatchGetUsersRequest{Ids: []int64{1, 2, 3}},
			expected: &userv1.BatchGetUsersResponse{
				Users: []*userv1.User{
					{Id: 1, Username: "alice"},
					{Id: 2, Username: "bob"},
					{Id: 3, Username: "charlie"},
				},
			},
		},
		"success: returns single user": {
			ctx:  context.Background(),
			args: &userv1.BatchGetUsersRequest{Ids: []int64{4}},
			expected: &userv1.BatchGetUsersResponse{
				Users: []*userv1.User{{Id: 4, Username: "dave"}},
			},
		},
		"success: returns empty list when no ids match": {
			ctx:      context.Background(),
			args:     &userv1.BatchGetUsersRequest{Ids: []int64{nonExistentUserID}},
			expected: &userv1.BatchGetUsersResponse{Users: []*userv1.User{}},
		},
		"success: empty ids list returns empty response": {
			ctx:      context.Background(),
			args:     &userv1.BatchGetUsersRequest{Ids: []int64{}},
			expected: &userv1.BatchGetUsersResponse{Users: []*userv1.User{}},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			resp, err := client.BatchGetUsers(tc.ctx, tc.args)

			if tc.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, resp)
			assert.Len(t, resp.Users, len(tc.expected.Users))
			// Create a map for order-independent comparison if needed, or assume datastore returns in arbitrary order
			// Actually the mock test assumed exactly the same order. Datastore `Find()` with `IN` clause usually returns in order of insertion or ID.
			// Let's just check if expected users are present.
			for _, expUser := range tc.expected.Users {
				var found bool
				for _, resUser := range resp.Users {
					if resUser.Id == expUser.Id && resUser.Username == expUser.Username {
						found = true
						break
					}
				}
				assert.Truef(t, found, "user %d (%s) not found in response", expUser.Id, expUser.Username)
			}
		})
	}
}
