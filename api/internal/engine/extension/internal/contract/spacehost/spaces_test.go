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
			w := newWorld()
			w.spaceErr = tt.spaceE

			result, err := spacehost.NewSpaces(spaceReader{world: w}).Get(context.Background(), tt.id)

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
			w := newWorld()
			w.spaces = tt.spaces
			w.spaceErr = tt.spaceE

			listed, err := spacehost.NewSpaces(spaceReader{world: w}).List(context.Background())

			require.Equal(t, tt.wantErr, err != nil)
			require.Equal(t, tt.want, listed)
		})
	}
}
