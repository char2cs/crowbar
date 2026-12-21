package spacehost_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/spacehost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestSpacesGet(t *testing.T) {
	tests := []struct {
		name   string
		id     string
		spaceE error
		want   wittypes.SpaceInfo
		failed wittypes.Error
	}{
		{name: "known space", id: spaceID, want: wittypes.SpaceInfo{Id: spaceID, Name: "Work", Root: spaceRoot}},
		{name: "unknown space", id: "other", failed: wittypes.ErrorNotFound{Value: "not found: space other"}},
		{name: "reader failure", id: spaceID, spaceE: fault.Failed{Reason: "disk"}, failed: wittypes.ErrorFailed{Value: "failed: disk"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := spaceReader{spaces: []space.Space{{ID: spaceID, Name: "Work", Root: spaceRoot}}, err: tt.spaceE}

			result, err := spacehost.NewSpaces(reader).Get(context.Background(), tt.id)

			require.NoError(t, err)
			require.Equal(t, tt.failed != nil, result.Failed)
			require.Equal(t, tt.failed, result.Err)
			require.Equal(t, tt.want, result.Ok)
		})
	}
}

func TestSpacesList(t *testing.T) {
	tests := []struct {
		name    string
		spaces  []space.Space
		spaceE  error
		want    []wittypes.SpaceInfo
		wantErr bool
	}{
		{name: "none", want: []wittypes.SpaceInfo{}},
		{
			name:   "two",
			spaces: []space.Space{{ID: "a", Name: "A", Root: "/a"}, {ID: "b", Name: "B", Root: "/b"}},
			want:   []wittypes.SpaceInfo{{Id: "a", Name: "A", Root: "/a"}, {Id: "b", Name: "B", Root: "/b"}},
		},
		{name: "reader failure", spaceE: fault.Failed{Reason: "disk"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := spaceReader{spaces: tt.spaces, err: tt.spaceE}

			listed, err := spacehost.NewSpaces(reader).List(context.Background())

			require.Equal(t, tt.wantErr, err != nil)
			require.Equal(t, tt.want, listed)
		})
	}
}

const (
	spaceID   = "space-1"
	spaceRoot = "/work"
)

type spaceReader struct {
	spaces []space.Space
	err    error
}

func (r spaceReader) Get(
	_ context.Context,
	id string,
) (
	space.Space,
	error,
) {
	for _, one := range r.spaces {
		if one.ID == id {
			return one, r.err
		}
	}
	return space.Space{}, fault.NotFound{What: "space " + id}
}

func (r spaceReader) List(
	_ context.Context,
) (
	[]space.Space,
	error,
) {
	return r.spaces, r.err
}
