package pairing_test

import (
	"context"
	"encoding/hex"
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	repoclient "github.com/char2cs/crowbar/api/internal/app/repository/client"
	"github.com/char2cs/crowbar/api/internal/app/usecase/pairing"
	pairingcode "github.com/char2cs/crowbar/api/internal/app/usecase/pairing/internal/code"
	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

type fakeClients struct {
	mu      sync.Mutex
	clients []domainclient.Client
	saveErr error
}

func (f *fakeClients) List(
	_ context.Context,
) (
	[]domainclient.Client,
	error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]domainclient.Client(nil), f.clients...), nil
}

func (f *fakeClients) Save(
	_ context.Context,
	c domainclient.Client,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.saveErr != nil {
		return f.saveErr
	}
	f.clients = append(f.clients, c)
	return nil
}

func (f *fakeClients) Revoke(
	_ context.Context,
	id string,
	at time.Time,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := range f.clients {
		if f.clients[i].ID == id {
			f.clients[i].RevokedAt = &at
			return nil
		}
	}
	return repoclient.ErrNotFound
}

func pairedAt() time.Time {
	return time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
}

func TestListReturnsEveryPairedClient(t *testing.T) {
	t.Parallel()

	revoked := pairedAt()
	tests := []struct {
		name    string
		seeded  []domainclient.Client
		wantLen int
	}{
		{name: "no clients", wantLen: 0},
		{
			name: "active and revoked clients are both listed",
			seeded: []domainclient.Client{
				{ID: "c1", Name: "laptop", PairedAt: pairedAt()},
				{ID: "c2", Name: "tablet", PairedAt: pairedAt(), RevokedAt: &revoked},
			},
			wantLen: 2,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			checkListLen(t, tc.seeded, tc.wantLen)
		})
	}
}

func checkListLen(
	t *testing.T,
	seeded []domainclient.Client,
	wantLen int,
) {
	t.Helper()
	store := &fakeClients{clients: seeded}
	_, clients := pairing.New(store, store, studioMac)

	got, err := clients.List(context.Background())
	require.NoError(t, err)
	assert.Len(t, got, wantLen)
}

func TestRevokeMarksClientOrReportsNotFound(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		id      string
		wantErr error
	}{
		{name: "known client is revoked", id: "c1"},
		{name: "unknown client is not found", id: "missing", wantErr: pairing.ErrClientNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			checkRevoke(t, tc.id, tc.wantErr)
		})
	}
}

func checkRevoke(
	t *testing.T,
	id string,
	wantErr error,
) {
	t.Helper()
	store := &fakeClients{clients: []domainclient.Client{{ID: "c1", Name: "laptop", PairedAt: pairedAt()}}}
	_, clients := pairing.New(store, store, studioMac)

	err := clients.Revoke(context.Background(), id, pairedAt())
	if wantErr != nil {
		require.ErrorIs(t, err, wantErr)
		return
	}
	require.NoError(t, err)
	listed, err := clients.List(context.Background())
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Equal(t, pairedAt(), *listed[0].RevokedAt)
}

const maxWrongGuesses = 10

type lifecycleCase struct {
	name    string
	guesses int
	second  bool
	useAt   time.Time
	wantErr error
}

func TestRedeemCodeLifecycle(t *testing.T) {
	t.Parallel()

	now := pairedAt()
	tests := []lifecycleCase{
		{name: "valid code redeems", useAt: now},
		{name: "redeem at the expiry instant still works", useAt: now.Add(pairing.CodeTTL)},
		{name: "expired code is refused", useAt: now.Add(pairing.CodeTTL + time.Second), wantErr: pairingcode.ErrCodeExpired},
		{name: "single use: second redeem is refused", useAt: now, second: true, wantErr: pairingcode.ErrNoCode},
		{name: "fewer wrong guesses keep the code", guesses: maxWrongGuesses - 1, useAt: now},
		{name: "wrong guess burns the code", guesses: maxWrongGuesses, useAt: now, wantErr: pairingcode.ErrNoCode},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			checkLifecycle(t, tc)
		})
	}
}

func checkLifecycle(
	t *testing.T,
	tc lifecycleCase,
) {
	t.Helper()
	store := &fakeClients{}
	codes, _ := pairing.New(store, store, studioMac)
	code := mintedCode(t, codes)
	failWrongGuesses(t, codes, code, tc.guesses)
	if tc.second {
		_, _, _, err := codes.Redeem(context.Background(), pairing.Request{Code: code, Name: "first"}, pairedAt())
		require.NoError(t, err)
	}

	_, _, _, err := codes.Redeem(context.Background(), pairing.Request{Code: code, Name: "x"}, tc.useAt)
	if tc.wantErr != nil {
		require.ErrorIs(t, err, tc.wantErr)
		return
	}
	require.NoError(t, err)
}

func failWrongGuesses(
	t *testing.T,
	codes pairing.Codes,
	code string,
	guesses int,
) {
	t.Helper()
	for range guesses {
		_, _, _, err := codes.Redeem(context.Background(), pairing.Request{Code: wrongCodeFor(code), Name: "x"}, pairedAt())
		require.ErrorIs(t, err, pairingcode.ErrBadCode)
	}
}

func mintedCode(
	t *testing.T,
	codes pairing.Codes,
) string {
	t.Helper()
	code, err := codes.Mint(pairedAt())
	require.NoError(t, err)
	return code
}

func wrongCodeFor(code string) string {
	if code == "000000" {
		return "000001"
	}
	return "000000"
}

func TestRedeemConcurrentRacersOnlyOneSucceeds(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		attempts int
	}{
		{name: "two racers", attempts: 2},
		{name: "twenty racers", attempts: 20},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			checkRacers(t, tc.attempts)
		})
	}
}

func checkRacers(
	t *testing.T,
	attempts int,
) {
	t.Helper()
	store := &fakeClients{}
	codes, _ := pairing.New(store, store, studioMac)
	now := pairedAt()
	code := mintedCode(t, codes)

	results := make(chan error, attempts)
	var wg sync.WaitGroup
	for i := range attempts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, _, err := codes.Redeem(context.Background(), pairing.Request{Code: code, Name: "racer-" + strconv.Itoa(i)}, now)
			results <- err
		}()
	}
	wg.Wait()
	close(results)

	successes := 0
	for err := range results {
		if err == nil {
			successes++
			continue
		}
		require.ErrorIs(t, err, pairingcode.ErrNoCode)
	}
	assert.Equal(t, 1, successes)
}

const tokenBytes = 32

func TestRedeemIssuesHexTokensOfThirtyTwoBytes(t *testing.T) {
	t.Parallel()

	store := &fakeClients{}
	codes, _ := pairing.New(store, store, studioMac)
	now := time.Now()
	seen := map[string]bool{}
	for range 16 {
		code, err := codes.Mint(now)
		require.NoError(t, err)
		token, _, _, err := codes.Redeem(context.Background(), pairing.Request{Code: code, Name: "x"}, now)
		require.NoError(t, err)

		raw, err := hex.DecodeString(token)
		require.NoError(t, err)
		assert.Len(t, raw, tokenBytes)
		assert.False(t, seen[token], "token %q issued twice", token)
		seen[token] = true
	}
}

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
	codes, _ := pairing.New(store, store, studioMac)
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
	codes, _ := pairing.New(store, store, studioMac)
	now := time.Now()
	code, err := codes.Mint(now)
	require.NoError(t, err)

	token, c, computer, err := codes.Redeem(context.Background(), pairing.Request{Code: code, Name: clientName}, now)
	require.NoError(t, err)
	assert.NotEmpty(t, token)
	assert.Equal(t, clientName, c.Name)
	assert.Equal(t, "Studio Mac", computer)
	assert.Equal(t, domainclient.HashToken(token), c.TokenHash)
	require.Len(t, store.clients, 1)
	assert.Equal(t, c.TokenHash, store.clients[0].TokenHash)
	assert.NotEqual(t, token, store.clients[0].TokenHash)
}

func TestRedeemNamesThePairingWhoseKeyIsHeld(t *testing.T) {
	t.Parallel()

	revoked := pairedAt()
	seeded := []domainclient.Client{
		{ID: "phone", Name: "phone", TokenHash: domainclient.HashToken("phone-key")},
		{ID: "tablet", Name: "phone", TokenHash: domainclient.HashToken("tablet-key")},
		{ID: "gone", Name: "phone", TokenHash: domainclient.HashToken("gone-key"), RevokedAt: &revoked},
	}
	tests := []struct {
		name string
		held string
		want string
	}{
		{name: "no key", held: ""},
		{name: "a key that works", held: "phone-key", want: "phone"},
		{name: "a key that was revoked", held: "gone-key"},
		{name: "a key of nobody", held: "other"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			store := &fakeClients{clients: append([]domainclient.Client(nil), seeded...)}
			codes, _ := pairing.New(store, store, studioMac)
			request := pairing.Request{Code: mintedCode(t, codes), Name: "phone", Held: tc.held}
			_, c, _, err := codes.Redeem(context.Background(), request, pairedAt())
			require.NoError(t, err)
			assert.Equal(t, tc.want, c.Replaces)
			assert.Nil(t, store.clients[0].RevokedAt, "nothing is revoked before the new key is used")
		})
	}
}

func TestRedeemFailedPersistKeepsCodeForRetry(t *testing.T) {
	t.Parallel()

	store := &fakeClients{saveErr: errors.New("disk full")}
	codes, _ := pairing.New(store, store, studioMac)
	now := time.Now()
	code, err := codes.Mint(now)
	require.NoError(t, err)

	_, _, _, err = codes.Redeem(context.Background(), pairing.Request{Code: code, Name: "laptop"}, now)
	require.ErrorContains(t, err, "pairing: persist client")

	store.saveErr = nil
	_, _, _, err = codes.Redeem(context.Background(), pairing.Request{Code: code, Name: "laptop"}, now)
	require.NoError(t, err)
}

func studioMac(
	context.Context,
) string {
	return "Studio Mac"
}

func TestDescribeNamesThisComputerInTheLinkAndItsPicture(t *testing.T) {
	store := &fakeClients{}
	codes, _ := pairing.New(store, store, studioMac)

	name, link, picture, err := codes.Describe(context.Background(), "482913", "7c1e", []string{"10.0.0.2:3737"})

	require.NoError(t, err)
	assert.Equal(t, "Studio Mac", name)
	assert.Equal(t, "crowbar://pair?a=10.0.0.2:3737&c=482913&f=7c1e&n=Studio%20Mac", link)
	assert.NotEmpty(t, picture)
}
