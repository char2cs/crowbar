package decoration_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/decoration"
	"github.com/char2cs/crowbar/api/internal/app/model/decorationview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

var errStore = errors.New("store down")

type fakeSource struct {
	snapshot shape.DecorationSnapshot
	err      error
	spaces   []string
}

func (f *fakeSource) Decorations(
	_ context.Context,
	spaceID string,
) (
	shape.DecorationSnapshot,
	error,
) {
	f.spaces = append(f.spaces, spaceID)
	return f.snapshot, f.err
}

func snapshotOf(
	t *testing.T,
	raw string,
) (
	snapshot shape.DecorationSnapshot,
) {
	t.Helper()
	require.NoError(t, json.Unmarshal([]byte(raw), &snapshot))
	return snapshot
}

func TestAccessSnapshot(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		err     error
		want    decorationview.SnapshotView
		wantErr error
	}{
		{
			"empty space keeps its revision",
			`{"revision":3,"entries":[]}`,
			nil,
			decorationview.SnapshotView{Revision: 3, Entries: []decorationview.EntryView{}},
			nil,
		},
		{
			"entries map to views",
			`{"revision":9,"entries":[{
				"key":{"owner":"git","space":"s1","target":{"kind":"file","id":"a.go"},"surface":"row.badges"},
				"items":[{"kind":"badge","data":{"text":"M"}}],
				"revision":9
			}]}`,
			nil,
			decorationview.SnapshotView{
				Revision: 9,
				Entries: []decorationview.EntryView{
					{
						Owner:      "git",
						Space:      "s1",
						TargetKind: "file",
						TargetID:   "a.go",
						Surface:    "row.badges",
						Items:      json.RawMessage(`[{"kind":"badge","data":{"text":"M"}}]`),
					},
				},
			},
			nil,
		},
		{
			"source failure is wrapped",
			`{"revision":0,"entries":[]}`,
			errStore,
			decorationview.SnapshotView{},
			errStore,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := &fakeSource{snapshot: snapshotOf(t, tc.raw), err: tc.err}
			access := decoration.New(source)

			got, err := access.Snapshot(context.Background(), "s1")

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
			assert.Equal(t, []string{"s1"}, source.spaces)
		})
	}
}
