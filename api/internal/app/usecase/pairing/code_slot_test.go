package pairing_test

import (
	"context"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/pairing"
)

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
		{name: "expired code is refused", useAt: now.Add(pairing.CodeTTL + time.Second), wantErr: pairing.ErrCodeExpired},
		{name: "single use: second redeem is refused", useAt: now, second: true, wantErr: pairing.ErrNoCode},
		{name: "fewer wrong guesses keep the code", guesses: maxWrongGuesses - 1, useAt: now},
		{name: "wrong guess burns the code", guesses: maxWrongGuesses, useAt: now, wantErr: pairing.ErrNoCode},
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
	codes, _ := pairing.New(store, store)
	code := mintedCode(t, codes)
	failWrongGuesses(t, codes, code, tc.guesses)
	if tc.second {
		_, _, err := codes.Redeem(context.Background(), code, "first", pairedAt())
		require.NoError(t, err)
	}

	_, _, err := codes.Redeem(context.Background(), code, "x", tc.useAt)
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
		_, _, err := codes.Redeem(context.Background(), wrongCodeFor(code), "x", pairedAt())
		require.ErrorIs(t, err, pairing.ErrBadCode)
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
	codes, _ := pairing.New(store, store)
	now := pairedAt()
	code := mintedCode(t, codes)

	results := make(chan error, attempts)
	var wg sync.WaitGroup
	for i := range attempts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, err := codes.Redeem(context.Background(), code, "racer-"+strconv.Itoa(i), now)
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
		require.ErrorIs(t, err, pairing.ErrNoCode)
	}
	assert.Equal(t, 1, successes)
}
