package follow_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/follow"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/domain/event"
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
	frames []event.Frame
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
	emit func(f event.Frame),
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

func chatScope() scope.Scope {
	return scope.Scope{Kind: scope.ScopeChat, Key: "t1"}
}

func row() event.Frame {
	return event.Frame{T: event.FrameRow, Kind: "row"}
}

type recordingPusher struct {
	mu     sync.Mutex
	limit  int
	frames []event.Frame
	live   []event.Frame
}

func (p *recordingPusher) Push(
	f event.Frame,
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
	f event.Frame,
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

func (p *recordingPusher) ids() (ids []string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, f := range append(append([]event.Frame{}, p.frames...), p.live...) {
		ids = append(ids, f.T+":"+f.ID)
	}
	return ids
}

func entity(
	id string,
) event.Frame {
	return event.Frame{T: event.FrameEntity, Kind: "folder", ID: id}
}

func wantedIDs(
	frames []event.Frame,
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
	src := &scriptedSource{frames: []event.Frame{row(), event.Synced("x"), row()}, err: problem.ErrNotFound}

	err := follow.NewFollow(chatScope(), out).Run(t.Context(), src, 7)

	require.NoError(t, err)
	assert.Equal(t, "t1", src.key)
	assert.EqualValues(t, 7, src.since)
	assert.Equal(t, []string{"row:", "synced:"}, wantedIDs(out.frames[:2]))
	assert.Equal(t, []string{"row:"}, wantedIDs(out.live))
	assert.Equal(t, event.ReasonRefused, out.frames[2].Reason)
	for _, f := range append(append([]event.Frame{}, out.frames...), out.live...) {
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
		{"source returns cleanly", &scriptedSource{}, event.ReasonResync, ""},
		{"source fails", &scriptedSource{err: problem.ErrNotFound}, event.ReasonRefused, problem.NotFound},
		{"source fails internally", &scriptedSource{err: errors.New("boom")}, event.ReasonRefused, problem.Internal},
		{"source panics", &scriptedSource{panics: true}, event.ReasonRefused, problem.Internal},
		{"source closes the scope itself", &scriptedSource{frames: []event.Frame{event.Closed("", event.ReasonDeleted, nil)}}, event.ReasonDeleted, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := &awaitingPusher{}

			err := follow.NewFollow(chatScope(), out).Run(t.Context(), tt.src, 0)

			require.NoError(t, err)
			require.Len(t, out.frames, 1)
			assert.Equal(t, event.FrameClosed, out.frames[0].T)
			assert.Equal(t, tt.reason, out.frames[0].Reason)
			assertProblem(t, out.frames[0], tt.code)
		})
	}
}

func assertProblem(
	t *testing.T,
	frame event.Frame,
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

	err := follow.NewFollow(chatScope(), out).Run(ctx, &scriptedSource{cancel: cancel, err: problem.ErrNotFound}, 0)

	require.NoError(t, err)
	assert.Empty(t, out.frames)
}

func TestFollow_RunReportsAClientThatFellBehind(t *testing.T) {
	out := &awaitingPusher{recordingPusher: recordingPusher{limit: 1}}
	src := &scriptedSource{frames: []event.Frame{row(), row(), row()}}

	err := follow.NewFollow(chatScope(), out).Run(t.Context(), src, 0)

	require.ErrorIs(t, err, follow.ErrFollowOverflow)
	assert.Len(t, out.frames, 1)
}

func TestFollow_RunDropsFramesWhileTheConnectionIsGone(t *testing.T) {
	out := &awaitingPusher{notReady: true}
	src := &scriptedSource{frames: []event.Frame{row()}}

	err := follow.NewFollow(chatScope(), out).Run(t.Context(), src, 0)

	require.NoError(t, err)
	assert.Equal(t, []string{"closed:"}, wantedIDs(out.frames))
}
