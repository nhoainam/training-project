package datastore

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPasswordLogic(t *testing.T) {
	password := "Secret123!"

	t.Run("Success: Hash and Verify", func(t *testing.T) {
		hashed, err := hashPassword(password)
		require.NoError(t, err)
		assert.NotEmpty(t, hashed)
		assert.True(t, isBcryptHash(hashed))

		assert.True(t, verifyPassword(password, hashed))
	})

	t.Run("Fail: Wrong password", func(t *testing.T) {
		hashed, _ := hashPassword(password)
		assert.False(t, verifyPassword("wrong", hashed))
	})

	t.Run("Error: Empty password", func(t *testing.T) {
		hashed, err := hashPassword(" ")
		assert.Error(t, err)
		assert.Empty(t, hashed)
	})

	t.Run("Fail: Invalid hash format", func(t *testing.T) {
		assert.False(t, verifyPassword(password, "not-a-bcrypt-hash"))
	})
}
