package presence_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence/refcount"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func TestPresenceMember_JoiningTwiceCountsOnce(t *testing.T) {
	rig := newPresenceRig()
	member := presence.NewMember(rig.presence)

	require.NoError(t, member.Join(t.Context(), threadScope("th1")))
	require.NoError(t, member.Join(t.Context(), threadScope("th1")))

	assert.JSONEq(t, `{"viewers":1}`, string(rig.presence.Rows()[0].Data))
}

func TestPresenceMember_CloseReleasesEveryCountAfterAnAbnormalDisconnect(t *testing.T) {
	rig := newPresenceRig()
	member := presence.NewMember(rig.presence)
	other := presence.NewMember(rig.presence)
	require.NoError(t, member.Join(t.Context(), spaceOne()))
	require.NoError(t, member.Join(t.Context(), threadScope("th1")))
	require.NoError(t, member.Join(t.Context(), threadScope("th2")))
	require.NoError(t, other.Join(t.Context(), threadScope("th2")))

	member.Close(t.Context())

	assert.ElementsMatch(t, []event.Name{event.SpaceOpened, event.ThreadOpened, event.ThreadOpened, event.ThreadClosed, event.SpaceClosed}, rig.emitter.names())
	assert.ElementsMatch(t, []string{"viewed:th1", "viewed:th2", "unviewed:th1"}, rig.runs.calls)
	rows := rig.presence.Rows()
	require.Len(t, rows, 1)
	assert.Equal(t, "th2", rows[0].ID)
}

func TestPresenceMember_LeaveIsOwnPerMember(t *testing.T) {
	rig := newPresenceRig()
	member := presence.NewMember(rig.presence)
	stranger := presence.NewMember(rig.presence)
	require.NoError(t, member.Join(t.Context(), spaceOne()))

	stranger.Leave(t.Context(), spaceOne())
	assert.Equal(t, []event.Name{event.SpaceOpened}, rig.emitter.names())
	member.Leave(t.Context(), spaceOne())

	assert.Equal(t, []event.Name{event.SpaceOpened, event.SpaceClosed}, rig.emitter.names())
}

func TestPresenceMember_ClosedMemberRefusesToJoin(t *testing.T) {
	rig := newPresenceRig()
	member := presence.NewMember(rig.presence)
	member.Close(t.Context())

	err := member.Join(t.Context(), spaceOne())

	require.ErrorIs(t, err, presence.ErrMemberClosed)
	assert.Empty(t, rig.emitter.names())
}

func TestPresenceMember_FailedJoinIsNotRemembered(t *testing.T) {
	rig := newPresenceRig()
	member := presence.NewMember(rig.presence)
	rig.emitter.err = assert.AnError
	require.Error(t, member.Join(t.Context(), spaceOne()))
	rig.emitter.err = nil

	require.NoError(t, member.Join(t.Context(), spaceOne()))

	assert.Equal(t, []event.Name{event.SpaceOpened}, rig.emitter.names())
}

type slowWatch struct {
	err     error
	entered chan string
	gates   map[string]chan struct{}
	stopped chan string
}

func (w *slowWatch) Start(
	_ context.Context,
	key string,
) error {
	w.entered <- key
	<-w.gates[key]
	return w.err
}

func (w *slowWatch) Stop(
	_ context.Context,
	key string,
) {
	w.stopped <- key
}

func slowMember() (
	member *presence.Member,
	watch *slowWatch,
) {
	watch = &slowWatch{
		entered: make(chan string, 8),
		gates:   map[string]chan struct{}{"t1": make(chan struct{}), "t2": make(chan struct{})},
		stopped: make(chan string, 8),
	}
	holder := refcount.New(map[subscription.Kind][]refcount.Resource{subscription.Files: {watch}})
	return presence.NewMember(presence.New(holder, &fakeEmitter{}, &fakeSink{})), watch
}

func filesScope(
	key string,
) subscription.Scope {
	return subscription.Scope{Kind: subscription.Files, Key: key}
}

func joining(
	ctx context.Context,
	member *presence.Member,
	key string,
) (
	result chan error,
) {
	result = make(chan error, 1)
	go func() { result <- member.Join(ctx, filesScope(key)) }()
	return result
}

type departure func(
	ctx context.Context,
	member *presence.Member,
)

func leaveFiles(
	ctx context.Context,
	member *presence.Member,
) {
	member.Leave(ctx, filesScope("t1"))
}

func closeMember(
	ctx context.Context,
	member *presence.Member,
) {
	member.Close(ctx)
}

func TestPresenceMember_ASlowJoinDoesNotHoldUpAnotherScope(t *testing.T) {
	member, watch := slowMember()
	first := joining(t.Context(), member, "t1")
	require.Equal(t, "t1", <-watch.entered)
	close(watch.gates["t2"])

	require.NoError(t, <-joining(t.Context(), member, "t2"))

	close(watch.gates["t1"])
	require.NoError(t, <-first)
}

func TestPresenceMember_AJoinThatWasLeftDuringItsStartHoldsNothing(t *testing.T) {
	tests := []struct {
		name  string
		leave departure
		want  error
	}{
		{
			name:  "left",
			leave: leaveFiles,
			want:  context.Canceled,
		},
		{
			name:  "closed",
			leave: closeMember,
			want:  presence.ErrMemberClosed,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			member, watch := slowMember()
			first := joining(t.Context(), member, "t1")
			<-watch.entered

			tt.leave(t.Context(), member)
			close(watch.gates["t1"])

			require.ErrorIs(t, <-first, tt.want)
			require.Equal(t, "t1", <-watch.stopped)
			require.Empty(t, watch.stopped)
		})
	}
}

func TestPresenceMember_AJoinAfterALeaveIsItsOwnWhileTheOldOneStillStarts(t *testing.T) {
	member, watch := slowMember()
	first := joining(t.Context(), member, "t1")
	<-watch.entered
	member.Leave(t.Context(), filesScope("t1"))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	require.ErrorIs(t, member.Join(ctx, filesScope("t1")), context.Canceled)

	second := joining(t.Context(), member, "t1")
	close(watch.gates["t1"])

	require.ErrorIs(t, <-first, context.Canceled)
	require.NoError(t, <-second)
	require.NoError(t, member.Join(t.Context(), filesScope("t1")))
	member.Leave(t.Context(), filesScope("t1"))
	require.Equal(t, "t1", <-watch.stopped)
}

func TestPresenceMember_ASecondJoinOfAJoiningScopeGetsItsOwnAnswer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		member, watch := slowMember()
		watch.err = errors.New("refused")
		first := joining(t.Context(), member, "t1")
		<-watch.entered
		second := joining(t.Context(), member, "t1")
		synctest.Wait()
		require.Empty(t, second)

		close(watch.gates["t1"])

		require.ErrorIs(t, <-first, watch.err)
		require.ErrorIs(t, <-second, watch.err)
		require.Empty(t, watch.stopped)
	})
}
