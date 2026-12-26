package presence_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type fakeInner struct {
	snap topic.Snapshot
	err  error
}

func (f fakeInner) Read(
	_ context.Context,
	_ string,
) (
	topic.Snapshot,
	error,
) {
	return f.snap, f.err
}

func TestPresenceReader_Read(t *testing.T) {
	tests := []struct {
		name    string
		inner   fakeInner
		chats   []string
		want    []string
		wantErr error
	}{
		{"the snapshot carries the viewers of every chat", fakeInner{snap: topic.Snapshot{Frames: []wire.Frame{{Kind: "entity", ID: "s1"}}}}, []string{"t1", "t2"}, []string{"entity", "presence", "presence"}, nil},
		{"no viewers adds no rows", fakeInner{snap: topic.Snapshot{Frames: []wire.Frame{{Kind: "entity", ID: "s1"}}}}, nil, []string{"entity"}, nil},
		{"a failed read sends no rows", fakeInner{err: problem.ErrNotFound}, []string{"t1"}, nil, problem.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newPresenceRig()
			joinChats(t, rig, tt.chats)
			reader := presence.NewReader(tt.inner, rig.presence)

			snap, err := reader.Read(t.Context(), "spaces")

			require.ErrorIs(t, err, tt.wantErr)
			assertKindsWhenRead(t, tt.wantErr, tt.want, snap.Frames)
		})
	}
}

func joinChats(
	t *testing.T,
	rig presenceRig,
	chats []string,
) {
	t.Helper()
	for _, chat := range chats {
		require.NoError(t, rig.presence.Join(t.Context(), threadScope(chat)))
	}
}

func frameKinds(
	frames []wire.Frame,
) (
	kinds []string,
) {
	kinds = []string{}
	for _, f := range frames {
		kinds = append(kinds, f.Kind)
	}
	return kinds
}

func assertKindsWhenRead(
	t *testing.T,
	failed error,
	want []string,
	frames []wire.Frame,
) {
	t.Helper()
	if failed == nil {
		assert.Equal(t, want, frameKinds(frames))
	}
}
