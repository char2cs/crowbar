package extension_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

func TestIgnoreClearer(t *testing.T) {
	tests := []struct {
		name    string
		folders []folder.Folder
		want    []ignoreCall
	}{
		{"clears every owned folder of every space", []folder.Folder{{OwnerKey: "a"}, {OwnerKey: "b"}}, []ignoreCall{
			{space: spaceOne, key: "a"},
			{space: spaceOne, key: "b"},
		}},
		{"leaves spaces without owned folders alone", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ignore := &recordingIgnore{}
			spaces := openSpaces{spaces: []space.Space{{ID: spaceOne}, {ID: spaceTwo}}}
			clearer := extension.NewIgnoreClearer(spaces, ownedFolders{folders: tt.folders}, ignore)

			err := clearer.Clear(context.Background(), demoID)

			require.NoError(t, err)
			require.Equal(t, tt.want, ignore.calls)
		})
	}
}
