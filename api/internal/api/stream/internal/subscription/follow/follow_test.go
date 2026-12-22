package follow_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/follow"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type awaitingPusher struct {
	recordingPusher
	notReady bool
}

func (p *awaitingPusher) Await(
	context.Context,
) (
	ready bool,
) {
	return !p.notReady
}

type scriptedSource struct {
	frames []wire.Frame
	err    error
	since  int64
	key    string
	cancel context.CancelFunc
	panics bool
}

func (s *scriptedSource) Attach(
	_ context.Context,
	key string,
	since int64,
	emit func(f wire.Frame),
) error {
	s.key, s.since = key, since
	if s.panics {
		empty := []int{}
		_ = empty[len(key)]
	}
	for _, f := range s.frames {
		emit(f)
	}
	if s.cancel != nil {
		s.cancel()
	}
	return s.err
}

func chatScope() subscription.Scope {
	return subscription.Scope{Kind: subscription.Chat, Key: "t1"}
}

func row() wire.Frame {
	return wire.Frame{T: wire.FrameRow, Kind: "row"}
}

type recordingPusher struct {
	mu     sync.Mutex
	limit  int
	frames []wire.Frame
	live   []wire.Frame
}

func (p *recordingPusher) Push(
	f wire.Frame,
) (
	accepted bool,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.limit > 0 && len(p.frames)+len(p.live) >= p.limit {
		return false
	}
	p.frames = append(p.frames, f)
	return true
}

func (p *recordingPusher) PushLive(
	f wire.Frame,
) (
	accepted bool,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.limit > 0 && len(p.frames)+len(p.live) >= p.limit {
		return false
	}
	p.live = append(p.live, f)
	return true
}

func wantedIDs(
	frames []wire.Frame,
) (
	ids []string,
) {
	for _, f := range frames {
		ids = append(ids, f.T+":"+f.ID)
	}
	return ids
}

func TestFollow_RunForwardsFramesUnderTheScopeAndGoesLiveAtSynced(t *testing.T) {
	out := &awaitingPusher{}
	src := &scriptedSource{frames: []wire.Frame{row(), wire.Synced("x"), row()}, err: problem.ErrNotFound}

	err := follow.New(chatScope(), out).Run(t.Context(), src, 7)

	require.NoError(t, err)
	assert.Equal(t, "t1", src.key)
	assert.EqualValues(t, 7, src.since)
	assert.Equal(t, []string{"row:", "synced:"}, wantedIDs(out.frames[:2]))
	assert.Equal(t, []string{"row:"}, wantedIDs(out.live))
	assert.Equal(t, wire.ReasonRefused, out.frames[2].Reason)
	for _, f := range append(append([]wire.Frame{}, out.frames...), out.live...) {
		assert.Equal(t, "chat:t1", f.Scope)
	}
}

func TestFollow_RunEnds(t *testing.T) {
	tests := []struct {
		name   string
		src    *scriptedSource
		reason string
		code   problem.Code
	}{
		{"source returns cleanly", &scriptedSource{}, wire.ReasonResync, ""},
		{"source fails", &scriptedSource{err: problem.ErrNotFound}, wire.ReasonRefused, problem.NotFound},
		{"source fails internally", &scriptedSource{err: errors.New("boom")}, wire.ReasonRefused, problem.Internal},
		{"source panics", &scriptedSource{panics: true}, wire.ReasonRefused, problem.Internal},
		{"source closes the scope itself", &scriptedSource{frames: []wire.Frame{wire.Closed("", wire.ReasonDeleted, nil)}}, wire.ReasonDeleted, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := &awaitingPusher{}

			err := follow.New(chatScope(), out).Run(t.Context(), tt.src, 0)

			require.NoError(t, err)
			require.Len(t, out.frames, 1)
			assert.Equal(t, wire.FrameClosed, out.frames[0].T)
			assert.Equal(t, tt.reason, out.frames[0].Reason)
			assertProblem(t, out.frames[0], tt.code)
		})
	}
}

func assertProblem(
	t *testing.T,
	frame wire.Frame,
	code problem.Code,
) {
	t.Helper()
	if code == "" {
		return
	}
	assert.Equal(t, code, frame.Problem.Code)
}

func TestFollow_RunSaysNothingWhenTheSubscriptionWasCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	out := &awaitingPusher{}

	err := follow.New(chatScope(), out).Run(ctx, &scriptedSource{cancel: cancel, err: problem.ErrNotFound}, 0)

	require.NoError(t, err)
	assert.Empty(t, out.frames)
}

func TestFollow_RunReportsAClientThatFellBehind(t *testing.T) {
	out := &awaitingPusher{recordingPusher: recordingPusher{limit: 1}}
	src := &scriptedSource{frames: []wire.Frame{row(), row(), row()}}

	err := follow.New(chatScope(), out).Run(t.Context(), src, 0)

	require.ErrorIs(t, err, follow.ErrOverflow)
	assert.Len(t, out.frames, 1)
}

func TestFollow_RunDropsFramesWhileTheConnectionIsGone(t *testing.T) {
	out := &awaitingPusher{notReady: true}
	src := &scriptedSource{frames: []wire.Frame{row()}}

	err := follow.New(chatScope(), out).Run(t.Context(), src, 0)

	require.NoError(t, err)
	assert.Equal(t, []string{"closed:"}, wantedIDs(out.frames))
}
