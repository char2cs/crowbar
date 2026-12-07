package pairing_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/pairing"
)

const codeDigitCount = 6

func TestMintIssuesSixDigitCodes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		mints int
	}{
		{name: "first mint", mints: 1},
		{name: "remint", mints: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			checkMintedCode(t, tc.mints)
		})
	}
}

func checkMintedCode(
	t *testing.T,
	mints int,
) {
	t.Helper()
	store := &fakeClients{}
	codes, _ := pairing.New(store, store)
	var code string
	for range mints {
		var err error
		code, err = codes.Mint(time.Now())
		require.NoError(t, err)
	}
	assert.Len(t, code, codeDigitCount)
	assert.Regexp(t, "^[0-9]{6}$", code)
}

func TestRedeemPersistsOnlyTheHashedToken(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		clientName string
	}{
		{name: "named client", clientName: "laptop"},
		{name: "empty name", clientName: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			checkRedeemPersists(t, tc.clientName)
		})
	}
}

func checkRedeemPersists(
	t *testing.T,
	clientName string,
) {
	t.Helper()
	store := &fakeClients{}
	codes, _ := pairing.New(store, store)
	now := time.Now()
	code, err := codes.Mint(now)
	require.NoError(t, err)

	token, c, err := codes.Redeem(context.Background(), code, clientName, now)
	require.NoError(t, err)
	assert.NotEmpty(t, token)
	assert.Equal(t, clientName, c.Name)
	assert.Equal(t, pairing.HashToken(token), c.TokenHash)
	require.Len(t, store.clients, 1)
	assert.Equal(t, c.TokenHash, store.clients[0].TokenHash)
	assert.NotEqual(t, token, store.clients[0].TokenHash)
}

func TestRedeemFailedPersistKeepsCodeForRetry(t *testing.T) {
	t.Parallel()

	store := &fakeClients{saveErr: errors.New("disk full")}
	codes, _ := pairing.New(store, store)
	now := time.Now()
	code, err := codes.Mint(now)
	require.NoError(t, err)

	_, _, err = codes.Redeem(context.Background(), code, "laptop", now)
	require.ErrorContains(t, err, "pairing: persist client")

	store.saveErr = nil
	_, _, err = codes.Redeem(context.Background(), code, "laptop", now)
	require.NoError(t, err)
}
