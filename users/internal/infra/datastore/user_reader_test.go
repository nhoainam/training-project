package datastore

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nhoainam/training-project/users/internal/testutil"
)

func TestUserReader_Login(t *testing.T) {
	db, _ := testutil.InitDB(t)
	ctx := WithDB(context.Background(), db)
	reader := NewUserReader()
	writer := NewUserWriter()

	username := "loginuser"
	password := "password123"

	// Pre-register user
	_, err := writer.Register(ctx, username, password)
	require.NoError(t, err)

	t.Run("Success: Login with correct credentials", func(t *testing.T) {
		user, err := reader.Login(ctx, username, password)

		require.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, username, user.Username)
	})

	t.Run("Error: Login with wrong password", func(t *testing.T) {
		user, err := reader.Login(ctx, username, "wrongpassword")

		assert.Error(t, err)
		assert.Nil(t, user)
		assert.Contains(t, err.Error(), "invalid username or password")
	})

	t.Run("Error: Login with non-existent user", func(t *testing.T) {
		user, err := reader.Login(ctx, "nonexistent", password)

		assert.Error(t, err)
		assert.Nil(t, user)
		assert.Contains(t, err.Error(), "invalid username or password")
	})
}
