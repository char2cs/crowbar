package spacehost_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/space"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/spacehost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestSpacesGet(t *testing.T) {
	tests := []struct {
		name   string
		id     string
		spaceE error
		want   runtime.SpaceInfo
		failed runtime.Error
	}{
		{name: "known space", id: SpaceID, want: runtime.SpaceInfo{Id: SpaceID, Name: "Work", Root: SpaceRoot}},
		{name: "unknown space", id: "other", failed: runtime.ErrorNotFound{Value: "not found: space other"}},
		{name: "reader failure", id: SpaceID, spaceE: fault.Failed{Reason: "disk"}, failed: runtime.ErrorFailed{Value: "failed: disk"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := NewWorld()
			w.SpaceErr = tt.spaceE

			result, err := spacehost.New(NewSpaceReader(w)).Get(context.Background(), tt.id)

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
		want    []runtime.SpaceInfo
		wantErr bool
	}{
		{name: "none", want: []runtime.SpaceInfo{}},
		{
			name:   "two",
			spaces: []space.Space{{ID: "a", Name: "A", Root: "/a"}, {ID: "b", Name: "B", Root: "/b"}},
			want:   []runtime.SpaceInfo{{Id: "a", Name: "A", Root: "/a"}, {Id: "b", Name: "B", Root: "/b"}},
		},
		{name: "reader failure", spaceE: fault.Failed{Reason: "disk"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := NewWorld()
			w.Spaces = tt.spaces
			w.SpaceErr = tt.spaceE

			listed, err := spacehost.New(NewSpaceReader(w)).List(context.Background())

			require.Equal(t, tt.wantErr, err != nil)
			require.Equal(t, tt.want, listed)
		})
	}
}
