package datastore

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nhoainam/training-project/users/internal/testutil"
)

func TestUserWriter_Register(t *testing.T) {
	db, _ := testutil.InitDB(t)
	ctx := WithDB(context.Background(), db)
	writer := NewUserWriter()

	t.Run("Success: Register new user", func(t *testing.T) {
		username := "newuser"
		password := "password123"

		user, err := writer.Register(ctx, username, password)

		require.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, username, user.Username)
		assert.NotZero(t, user.ID)
	})

	t.Run("Error: Register existing user", func(t *testing.T) {
		username := "existinguser"
		password := "password123"

		_, err := writer.Register(ctx, username, password)
		require.NoError(t, err)

		_, err = writer.Register(ctx, username, "newpassword")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "username already exists")
	})
}
