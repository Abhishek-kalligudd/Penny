package auth

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestTokenManagerIssueValidateExpiry(t *testing.T) {
	baseTime := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	now := baseTime
	mgr := NewTokenManager("test-secret-key-32-bytes-minimum", 15*time.Minute).WithClock(func() time.Time {
		return now
	})

	token, err := mgr.IssueAccessToken("user-123", "user@example.com")
	require.NoError(t, err)
	require.NotEmpty(t, token)

	t.Run("valid token within ttl", func(t *testing.T) {
		now = baseTime.Add(5 * time.Minute)
		claims, err := mgr.ValidateAccessToken(token)
		require.NoError(t, err)
		require.Equal(t, "user-123", claims.Subject)
		require.Equal(t, "user@example.com", claims.Email)
	})

	t.Run("expired token fails validation", func(t *testing.T) {
		now = baseTime.Add(16 * time.Minute)
		_, err := mgr.ValidateAccessToken(token)
		require.Error(t, err)
	})

	t.Run("wrong secret fails validation", func(t *testing.T) {
		now = baseTime.Add(1 * time.Minute)
		other := NewTokenManager("different-secret", 15*time.Minute).WithClock(func() time.Time {
			return now
		})
		_, err := other.ValidateAccessToken(token)
		require.Error(t, err)
	})
}
