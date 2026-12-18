package ownership_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/foldertest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type brokenPaths struct{ world *foldertest.World }

func (p brokenPaths) EvalSymlinks(
	_ string,
) (
	string,
	error,
) {
	return "", errors.New("permission denied")
}

func (p brokenPaths) Exists(
	path string,
) bool {
	return p.world.Exists(path)
}

func TestFoldersResolveFollowsTheLongestExistingAncestor(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		arrange []func(*foldertest.World)
		refused bool
	}{
		{name: "a missing leaf under an existing parent", path: "/work/a/missing", arrange: []func(*foldertest.World){foldertest.WithResolves(map[string]string{"/work/a": "/work/a"})}},
		{name: "a missing chain under a symlinked ancestor", path: "/link/x/y", arrange: []func(*foldertest.World){foldertest.WithResolves(map[string]string{"/link": "/work/real"})}},
		{name: "nothing under an existing root", path: "/ghost/x", refused: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := foldertest.NewWorld().Arrange(tt.arrange...)

			result, err := w.Api().Upsert(w.UserCtx(t), foldertest.ReadySpec(foldertest.RepoKey, tt.path), nil)

			require.NoError(t, err)
			require.Equal(t, tt.refused, result.Failed)
		})
	}
}

func TestFoldersResolveSurfacesAFilesystemFailure(t *testing.T) {
	w := foldertest.NewWorld()

	result, err := w.ApiWithPaths(brokenPaths{world: w}).Upsert(w.UserCtx(t), foldertest.ReadySpec(foldertest.RepoKey, "/work/a"), nil)

	require.NoError(t, err)
	require.IsType(t, runtime.ErrorInvalid{}, foldertest.WiredError(t, result.Err))
}
