package claim_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/claim"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/testutil/memory"
)

const (
	owner extension.ID = "tracker"
	key   string       = "run-1/review"
)

type watchedLocks struct {
	claim.Locks
	asked chan struct{}
}

func (w watchedLocks) Lock(
	ctx context.Context,
	id string,
) (
	func(),
	error,
) {
	w.asked <- struct{}{}
	return w.Locks.Lock(ctx, id)
}

func newStore() *memory.Store[agent.ClaimCancellation] {
	return memory.NewStore(func(c agent.ClaimCancellation) string { return c.Thread })
}

func newClaims(
	store *memory.Store[agent.ClaimCancellation],
) claim.Keys {
	return claim.New(store, exclusion.NewLocks())
}

func started(
	t *testing.T,
	claims claim.Keys,
	by extension.ID,
	under string,
) (
	threads []string,
	err error,
) {
	t.Helper()
	err = claims.Start(t.Context(), by, under, func(
		_ context.Context,
		thread string,
	) error {
		threads = append(threads, thread)
		return nil
	})
	return threads, err
}

func TestClaimsThread(t *testing.T) {
	first := newClaims(newStore()).Thread(owner, key)
	tests := []struct {
		name  string
		owner extension.ID
		key   string
		same  bool
	}{
		{name: "the same key names the same thread, also after a restart", owner: owner, key: key, same: true},
		{name: "another key names another", owner: owner, key: key + "/2"},
		{name: "another extension's key names another", owner: "board", key: key},
		{name: "the border between owner and key counts", owner: owner + "r", key: key[1:]},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := newClaims(newStore()).Thread(tc.owner, tc.key)

			assert.Equal(t, tc.same, got == first)
			assert.NoError(t, uuid.Validate(got))
		})
	}
}

func TestClaimsStart_BeginsTheThreadTheKeyNames(t *testing.T) {
	claims := newClaims(newStore())

	threads, err := started(t, claims, owner, key)

	require.NoError(t, err)
	assert.Equal(t, []string{claims.Thread(owner, key)}, threads)
}

func beginWith(
	failure error,
) func(context.Context, string) error {
	return func(
		context.Context,
		string,
	) error {
		return failure
	}
}

func TestClaimsStart_ReportsWhyItDidNotBegin(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name    string
		failing error
		begin   error
	}{
		{name: "beginning failed", begin: boom},
		{name: "the store cannot be read", failing: boom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := newStore()
			store.Failing = tc.failing

			err := newClaims(store).Start(t.Context(), owner, key, beginWith(tc.begin))

			assert.ErrorIs(t, err, boom)
		})
	}
}

func startNothing(
	ctx context.Context,
	claims claim.Keys,
) error {
	return claims.Start(ctx, owner, key, beginWith(nil))
}

func cancel(
	ctx context.Context,
	claims claim.Keys,
) error {
	return claims.Cancel(ctx, owner, key)
}

func TestClaims_ACallerThatGaveUpWaitingChangesNothing(t *testing.T) {
	tests := []struct {
		name string
		act  func(context.Context, claim.Keys) error
	}{
		{name: "starting", act: startNothing},
		{name: "cancelling", act: cancel},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store, locks := newStore(), exclusion.NewLocks()
			claims := claim.New(store, locks)
			unlock, err := locks.Lock(t.Context(), claims.Thread(owner, key))
			require.NoError(t, err)
			defer unlock()
			gone, leave := context.WithCancel(t.Context())
			leave()

			err = tc.act(gone, claims)

			require.ErrorIs(t, err, context.Canceled)
			assert.Empty(t, store.Rows)
		})
	}
}

func TestClaimsCancel_UsesTheKeyUpAlsoAfterARestart(t *testing.T) {
	store := newStore()
	require.NoError(t, newClaims(store).Cancel(t.Context(), owner, key))
	restarted := newClaims(store)

	threads, err := started(t, restarted, owner, key)

	require.ErrorIs(t, err, claim.ErrCancelled)
	assert.Empty(t, threads)
	other, err := started(t, restarted, owner, key+"/2")
	require.NoError(t, err)
	assert.Len(t, other, 1)
}

func TestClaimsCancel_ReportsAStoreThatCannotSave(t *testing.T) {
	store := newStore()
	store.Failing = errors.New("boom")

	err := newClaims(store).Cancel(t.Context(), owner, key)

	assert.ErrorIs(t, err, store.Failing)
}

func TestClaimsCancel_WaitsForTheStartThatIsUnderWay(t *testing.T) {
	locks := watchedLocks{Locks: exclusion.NewLocks(), asked: make(chan struct{}, 2)}
	claims := claim.New(newStore(), locks)
	beginning, release, begun := make(chan struct{}), make(chan struct{}), make(chan struct{})
	start := make(chan error, 1)
	go func() {
		start <- claims.Start(context.Background(), owner, key, func(
			context.Context,
			string,
		) error {
			close(beginning)
			<-release
			close(begun)
			return nil
		})
	}()
	<-locks.asked
	<-beginning
	cancelled := make(chan bool, 1)
	go func() {
		err := claims.Cancel(context.Background(), owner, key)
		select {
		case <-begun:
			cancelled <- err == nil
		default:
			cancelled <- false
		}
	}()
	<-locks.asked

	close(release)

	assert.True(t, <-cancelled, "cancel returned while the start was still under way")
	require.NoError(t, <-start)
}
