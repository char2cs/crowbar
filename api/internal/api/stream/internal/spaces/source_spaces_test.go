package spaces_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/spaces"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type fakeSpaces struct {
	listed []space.Space
	err    error
}

func (f fakeSpaces) List(
	context.Context,
) (
	[]space.Space,
	error,
) {
	return f.listed, f.err
}

type fakeHead struct {
	cursor read.ReadCursor
	err    error
}

func (f fakeHead) Head(
	context.Context,
) (
	cursor read.ReadCursor,
	err error,
) {
	return f.cursor, f.err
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

func TestSourceSpaces_ReadSnapshotsEverySpaceWithTheCursor(t *testing.T) {
	src := spaces.NewSourceSpaces(
		fakeSpaces{listed: []space.Space{
			{ID: "b", Name: "Beta", Root: "/r/b", Order: 2, Icon: space.Icon{Emoji: "x"}},
			{ID: "a", Name: "Alpha", Root: "/r/a", Order: 1, Icon: space.Icon{HasImage: true, ImageVersion: 3}},
		}},
		fakeHead{cursor: read.ReadCursor{"outbox": 7}},
	)

	snap, err := src.Read(t.Context(), "")

	require.NoError(t, err)
	assert.Equal(t, read.ReadCursor{"outbox": 7}, snap.Cursor)
	require.Len(t, snap.Frames, 2)
	assert.Equal(t, []string{"entity:a", "entity:b"}, wantedIDs(snap.Frames))
	assert.JSONEq(
		t,
		`{"id":"a","name":"Alpha","root":"/r/a","order":1,"avatarUrl":"/v1/spaces/a/icon?v=3"}`,
		string(snap.Frames[0].Data),
	)
	assert.Equal(t, spaces.SpaceEntityKind, snap.Frames[0].Kind)
}

func TestSourceSpaces_ReadFailures(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name   string
		spaces fakeSpaces
		head   fakeHead
	}{
		{"head fails", fakeSpaces{}, fakeHead{err: boom}},
		{"list fails", fakeSpaces{err: boom}, fakeHead{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := spaces.NewSourceSpaces(tt.spaces, tt.head).Read(t.Context(), "")

			require.ErrorIs(t, err, boom)
		})
	}
}

func TestSourceSpaces_FramesCarryNoRepoVocabulary(t *testing.T) {
	src := spaces.NewSourceSpaces(
		fakeSpaces{listed: []space.Space{{ID: "a", Name: "Alpha", Root: "/r/a", Icon: space.Icon{Emoji: "x"}}}},
		fakeHead{},
	)

	snap, err := src.Read(t.Context(), "")
	require.NoError(t, err)
	var fields map[string]any
	require.NoError(t, json.Unmarshal(snap.Frames[0].Data, &fields))

	for _, banned := range []string{"repo", "repoId", "path", "branch", "git", "worktree", "workspace", "lastActivity"} {
		assert.NotContains(t, fields, banned)
	}
}

func TestSourceSpaces_DeltasFollowTheSnapshotThroughTheJoin(t *testing.T) {
	src := spaces.NewSourceSpaces(fakeSpaces{listed: []space.Space{{ID: "a", Name: "Alpha"}}}, fakeHead{})
	out := &recordingPusher{}
	scope := scope.Scope{Kind: scope.ScopeSpaces}
	join := join.NewReadJoin(scope, out)
	snap, err := src.Read(t.Context(), "")
	require.NoError(t, err)
	require.True(t, join.Complete(snap))

	created, err := src.Upserted(space.Space{ID: "b", Name: "Beta"})
	require.NoError(t, err)
	renamed, err := src.Upserted(space.Space{ID: "a", Name: "Renamed"})
	require.NoError(t, err)
	iconed, err := src.Upserted(space.Space{ID: "a", Name: "Renamed", Icon: space.Icon{Emoji: "x"}})
	require.NoError(t, err)
	for _, d := range []read.ReadDelta{created, renamed, iconed, src.Removed("b")} {
		require.True(t, join.Offer(d))
	}

	assert.Equal(t, []string{"entity:a", "synced:"}, wantedIDs(out.frames))
	assert.Equal(t, []string{"entity:b", "entity:a", "entity:a", "entity:b"}, wantedIDs(out.live))
	assert.JSONEq(t, `{"id":"a","name":"Renamed","root":"","order":0,"avatarEmoji":"x"}`, string(out.live[2].Data))
	assert.Equal(t, event.Frame{T: event.FrameEntity, Scope: "spaces", Kind: spaces.SpaceEntityKind, ID: "b", Gone: true}, out.live[3])
}
