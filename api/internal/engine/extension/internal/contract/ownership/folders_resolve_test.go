package ownership_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type brokenPaths struct{ world *world }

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
		arrange []func(*world)
		refused bool
	}{
		{name: "a missing leaf under an existing parent", path: "/work/a/missing", arrange: []func(*world){withResolves(map[string]string{"/work/a": "/work/a"})}},
		{name: "a missing chain under a symlinked ancestor", path: "/link/x/y", arrange: []func(*world){withResolves(map[string]string{"/link": "/work/real"})}},
		{name: "nothing under an existing root", path: "/ghost/x", refused: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld().arrange(tt.arrange...)

			result, err := w.api().Upsert(w.userCtx(t), readySpec(repoKey, tt.path), nil)

			require.NoError(t, err)
			require.Equal(t, tt.refused, result.Failed)
		})
	}
}

func TestFoldersResolveSurfacesAFilesystemFailure(t *testing.T) {
	w := newWorld()

	result, err := w.apiWithPaths(brokenPaths{world: w}).Upsert(w.userCtx(t), readySpec(repoKey, "/work/a"), nil)

	require.NoError(t, err)
	require.IsType(t, wittypes.ErrorInvalid{}, wiredError(t, result.Err))
}
