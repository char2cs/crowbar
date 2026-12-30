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
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/claim"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/testutil/memory"
)

const (
	owner extension.ID = "tracker"
	key   string       = "run-1/review"
)

type chats struct {
	made    map[string]bool
	failing error
}

func newChats() *chats {
	return &chats{made: map[string]bool{}}
}

func (c *chats) Get(
	_ context.Context,
	id string,
) (
	record.Record,
	error,
) {
	if c.failing != nil {
		return record.Record{}, c.failing
	}
	if !c.made[id] {
		return record.Record{}, record.ErrNotFound
	}
	return record.Record{ID: id}, nil
}

func (c *chats) make(
	_ context.Context,
	id string,
) error {
	c.made[id] = true
	return nil
}

func newStore() *memory.Store[agent.ClaimCancellation] {
	return memory.NewStore(func(c agent.ClaimCancellation) string { return c.Thread })
}

func newClaims(
	store *memory.Store[agent.ClaimCancellation],
) claim.Keys {
	return claim.New(store, exclusion.NewLocks(), newChats())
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
			claims := claim.New(store, locks, newChats())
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

func TestClaimsCancel_OnlyAKeyWithoutAChatIsUsedUp(t *testing.T) {
	tests := []struct {
		name    string
		before  func(context.Context, claim.Keys, *chats) error
		want    error
		threads int
	}{
		{name: "a key with a chat still answers with it", before: startChat, threads: 1},
		{name: "a key cancelled before its start is refused", before: startNone, want: claim.ErrCancelled},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store, made := newStore(), newChats()
			claims := claim.New(store, exclusion.NewLocks(), made)
			require.NoError(t, tc.before(t.Context(), claims, made))
			require.NoError(t, claims.Cancel(t.Context(), owner, key))
			restarted := claim.New(store, exclusion.NewLocks(), made)

			assertStarts(t, claims, tc.threads, tc.want)
			assertStarts(t, restarted, tc.threads, tc.want)
		})
	}
}

func assertStarts(
	t *testing.T,
	claims claim.Keys,
	count int,
	want error,
) {
	t.Helper()
	threads, err := started(t, claims, owner, key)
	require.ErrorIs(t, err, want)
	assert.Len(t, threads, count)
	assert.Subset(t, []string{claims.Thread(owner, key)}, threads)
}

func startChat(
	ctx context.Context,
	claims claim.Keys,
	made *chats,
) error {
	return claims.Start(ctx, owner, key, made.make)
}

func startNone(
	context.Context,
	claim.Keys,
	*chats,
) error {
	return nil
}

func TestClaimsCancel_ReportsWhatItCouldNotDo(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name  string
		store error
		chats error
	}{
		{name: "the cancellation cannot be saved", store: boom},
		{name: "the chats cannot be read", chats: boom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store, made := newStore(), newChats()
			store.Failing, made.failing = tc.store, tc.chats

			err := claim.New(store, exclusion.NewLocks(), made).Cancel(t.Context(), owner, key)

			assert.ErrorIs(t, err, boom)
		})
	}
}

type oneHolder struct {
	held    chan struct{}
	blocked chan struct{}
}

func (o oneHolder) Lock(
	ctx context.Context,
	_ string,
) (
	func(),
	error,
) {
	select {
	case o.held <- struct{}{}:
		return o.unlock, nil
	default:
	}
	o.blocked <- struct{}{}
	select {
	case o.held <- struct{}{}:
		return o.unlock, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (o oneHolder) unlock() { <-o.held }

type pause struct {
	turn    chan struct{}
	entered chan struct{}
	release chan struct{}
}

func holdingTheFirst() (p pause) {
	p = pause{turn: make(chan struct{}, 1), entered: make(chan struct{}), release: make(chan struct{})}
	p.turn <- struct{}{}
	return p
}

func (p pause) wait() {
	select {
	case <-p.turn:
	default:
		return
	}
	close(p.entered)
	<-p.release
}

type pausingStore struct {
	*memory.Store[agent.ClaimCancellation]
	pause pause
}

func (s pausingStore) Save(
	ctx context.Context,
	item agent.ClaimCancellation,
) error {
	s.pause.wait()
	return s.Store.Save(ctx, item)
}

type call func(context.Context, claim.Keys, func(context.Context, string) error) error

func starting(
	ctx context.Context,
	claims claim.Keys,
	begin func(context.Context, string) error,
) error {
	return claims.Start(ctx, owner, key, begin)
}

func cancelling(
	ctx context.Context,
	claims claim.Keys,
	_ func(context.Context, string) error,
) error {
	return claims.Cancel(ctx, owner, key)
}

func pausingBegin(
	held pause,
	made *chats,
) func(context.Context, string) error {
	return func(
		ctx context.Context,
		id string,
	) error {
		held.wait()
		return made.make(ctx, id)
	}
}

func noting(
	entered chan struct{},
) func(context.Context, string) error {
	return func(
		context.Context,
		string,
	) error {
		entered <- struct{}{}
		return nil
	}
}

func running(
	act call,
	claims claim.Keys,
	begin func(context.Context, string) error,
) (done chan error) {
	done = make(chan error, 1)
	go func() { done <- act(context.Background(), claims, begin) }()
	return done
}

func requireBlocked(
	t *testing.T,
	blocked <-chan struct{},
	entered <-chan struct{},
	done <-chan error,
) {
	t.Helper()
	select {
	case <-blocked:
	case <-entered:
		t.Fatal("the second caller began while the first held the key")
	case err := <-done:
		t.Fatalf("the second caller went ahead while the first held the key: %v", err)
	}
}

func TestClaims_ASecondCallerWaitsUntilTheFirstIsThrough(t *testing.T) {
	tests := []struct {
		name    string
		first   call
		second  call
		want    error
		begins  int
		cancels int
	}{
		{name: "two starts at once", first: starting, second: starting, begins: 1},
		{name: "a cancel while a start is under way", first: starting, second: cancelling},
		{name: "a start while a cancel is under way", first: cancelling, second: starting, want: claim.ErrCancelled, cancels: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			held := holdingTheFirst()
			store := pausingStore{Store: newStore(), pause: held}
			locks := oneHolder{held: make(chan struct{}, 1), blocked: make(chan struct{}, 1)}
			made, entered := newChats(), make(chan struct{}, 1)
			claims := claim.New(store, locks, made)
			first := running(tc.first, claims, pausingBegin(held, made))
			<-held.entered

			second := running(tc.second, claims, noting(entered))

			requireBlocked(t, locks.blocked, entered, second)
			assert.Empty(t, entered)
			close(held.release)
			require.NoError(t, <-first)
			require.ErrorIs(t, <-second, tc.want)
			assert.Len(t, entered, tc.begins)
			assert.Len(t, store.Rows, tc.cancels)
		})
	}
}
