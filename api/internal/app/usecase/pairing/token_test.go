package pairing_test

import (
	"context"
	"encoding/hex"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/pairing"
)

const tokenBytes = 32

func TestHashTokenIsDeterministicAndDistinct(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		left   string
		right  string
		wantEq bool
	}{
		{name: "same input hashes equal", left: "a", right: "a", wantEq: true},
		{name: "different inputs hash apart", left: "a", right: "b", wantEq: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.wantEq, pairing.HashToken(tc.left) == pairing.HashToken(tc.right))
		})
	}
}

func TestRedeemIssuesHexTokensOfThirtyTwoBytes(t *testing.T) {
	t.Parallel()

	store := &fakeClients{}
	codes, _ := pairing.New(store, store)
	now := time.Now()
	seen := map[string]bool{}
	for range 16 {
		code, err := codes.Mint(now)
		require.NoError(t, err)
		token, _, err := codes.Redeem(context.Background(), code, "x", now)
		require.NoError(t, err)

		raw, err := hex.DecodeString(token)
		require.NoError(t, err)
		assert.Len(t, raw, tokenBytes)
		assert.False(t, seen[token], "token %q issued twice", token)
		seen[token] = true
	}
}
