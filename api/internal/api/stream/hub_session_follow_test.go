package stream_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type holdingSource struct {
	frames  []wire.Frame
	stopped chan string
}

func (s *holdingSource) Attach(
	ctx context.Context,
	key string,
	_ int64,
	emit func(f wire.Frame),
) error {
	for _, f := range s.frames {
		emit(f)
	}
	<-ctx.Done()
	if s.stopped != nil {
		s.stopped <- key
	}
	return nil
}

func TestHubSession_SubToAChatFollowsItAndCountsTheViewer(t *testing.T) {
	rig := newHubRig(t, &holdingSource{frames: []wire.Frame{row(), wire.Synced("")}})
	client := rig.connect(t)

	client.sub(t, "chat:t1")
	frames := []wire.Frame{client.socket.frame(t), client.socket.frame(t)}

	assert.Equal(t, []string{"row:", "synced:"}, wantedIDs(frames))
	assert.Equal(t, "chat:t1", frames[0].Scope)
	assert.Equal(t, []event.Name{event.ThreadOpened}, rig.emitter.names())
	assert.Equal(t, []string{"viewed:t1"}, rig.runs.calls)
}

func TestHubSession_UnsubStopsTheFollowAndUnviewsTheChat(t *testing.T) {
	stopped := make(chan string, 1)
	rig := newHubRig(t, &holdingSource{frames: []wire.Frame{wire.Synced("")}, stopped: stopped})
	client := rig.connect(t)
	client.sub(t, "chat:t1")
	client.synced(t, "chat:t1")

	client.unsub(t, "chat:t1")

	assert.Equal(t, "t1", <-stopped)
	client.leave(t)
	assert.Equal(t, []string{"viewed:t1", "unviewed:t1"}, rig.runs.calls)
}

func TestHubSession_DisconnectStopsEveryFollow(t *testing.T) {
	stopped := make(chan string, 2)
	rig := newHubRig(t, &holdingSource{frames: []wire.Frame{wire.Synced("")}, stopped: stopped})
	client := rig.connect(t)
	client.sub(t, "chat:t1")
	client.synced(t, "chat:t1")
	client.sub(t, "chat:t2")
	client.synced(t, "chat:t2")

	client.leave(t)

	assert.ElementsMatch(t, []string{"t1", "t2"}, []string{<-stopped, <-stopped})
	assert.ElementsMatch(t, []string{"viewed:t1", "viewed:t2", "unviewed:t1", "unviewed:t2"}, rig.runs.calls)
}

func TestHubSession_AFollowThatEndsReleasesTheChat(t *testing.T) {
	tests := []struct {
		name   string
		source *scriptedSource
		reason string
	}{
		{"source returns", &scriptedSource{}, wire.ReasonResync},
		{"source refuses", &scriptedSource{err: problem.ErrNotFound}, wire.ReasonRefused},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newHubRig(t, tt.source)
			client := rig.connect(t)

			client.sub(t, "chat:t1")
			frame := client.socket.frame(t)
			client.leave(t)

			assert.Equal(t, wire.FrameClosed, frame.T)
			assert.Equal(t, tt.reason, frame.Reason)
			assert.Equal(t, "chat:t1", frame.Scope)
			assert.Equal(t, []string{"viewed:t1", "unviewed:t1"}, rig.runs.calls)
		})
	}
}

func TestHubSession_AChatAlreadyFollowedIsNotFollowedTwice(t *testing.T) {
	rig := newHubRig(t, &holdingSource{frames: []wire.Frame{wire.Synced("")}})
	client := rig.connect(t)
	client.sub(t, "chat:t1")
	client.synced(t, "chat:t1")

	client.sub(t, "chat:t1")
	client.sub(t, "space:s1")
	client.synced(t, "space:s1")

	require.Equal(t, []string{"viewed:t1"}, rig.runs.calls)
}
