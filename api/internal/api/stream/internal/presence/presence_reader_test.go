package presence_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type fakeInner struct {
	snap read.ReadSnapshot
	err  error
}

func (f fakeInner) Read(
	_ context.Context,
	_ string,
) (
	read.ReadSnapshot,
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
		{"the snapshot carries the viewers of every chat", fakeInner{snap: read.ReadSnapshot{Frames: []event.Frame{{Kind: "entity", ID: "s1"}}}}, []string{"t1", "t2"}, []string{"entity", "presence", "presence"}, nil},
		{"no viewers adds no rows", fakeInner{snap: read.ReadSnapshot{Frames: []event.Frame{{Kind: "entity", ID: "s1"}}}}, nil, []string{"entity"}, nil},
		{"a failed read sends no rows", fakeInner{err: problem.ErrNotFound}, []string{"t1"}, nil, problem.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newPresenceRig()
			for _, chat := range tt.chats {
				require.NoError(t, rig.presence.Join(t.Context(), threadScope(chat)))
			}
			reader := presence.PresenceReader{Inner: tt.inner, Presence: rig.presence}

			snap, err := reader.Read(t.Context(), "spaces")

			require.ErrorIs(t, err, tt.wantErr)
			kinds := []string{}
			for _, f := range snap.Frames {
				kinds = append(kinds, f.Kind)
			}
			if tt.wantErr == nil {
				assert.Equal(t, tt.want, kinds)
			}
		})
	}
}
