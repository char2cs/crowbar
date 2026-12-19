package folder_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
)

func TestGranted_PathsTheExtensionEngineAdmittedAreNotCheckedAgain(t *testing.T) {
	tests := []struct {
		name string
		path string
	}{
		{"a path under the space", repoPath},
		{"a path elsewhere", "/granted/elsewhere"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			folders := folder.NewExtensionFolders(seeded(t))
			spec := owned.Spec{SpaceID: space, Key: "wt", Path: tc.path, State: domainfolder.Ready()}

			written, err := folders.Upsert(ctx, extensionName, spec, 0)

			require.NoError(t, err)
			assert.Equal(t, tc.path, written.Path)
		})
	}
}
