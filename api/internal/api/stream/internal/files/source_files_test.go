package files_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/files"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type fakeFilesRoots map[string]string

func (f fakeFilesRoots) Root(
	_ context.Context,
	key string,
) (
	root string,
	err error,
) {
	root, found := f[key]
	if !found {
		return "", problem.New(problem.NotFound, "no such root")
	}
	return root, nil
}

func TestSourceFiles_AdmitsAThreadOrASpaceKey(t *testing.T) {
	src := files.NewSourceFiles(fakeFilesRoots{"thread-1": "/w/a", "space-1": "/w"})
	for _, key := range []string{"thread-1", "space-1"} {
		t.Run(key, func(t *testing.T) {
			err := src.Admit(t.Context(), scope.Scope{Kind: scope.ScopeFiles, Key: key})

			require.NoError(t, err)
		})
	}
}

func TestSourceFiles_RefusesAKeyWithNoRoot(t *testing.T) {
	err := files.NewSourceFiles(fakeFilesRoots{}).Admit(t.Context(), scope.Scope{Kind: scope.ScopeFiles, Key: "nope"})

	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}

func TestSourceFiles_ReadSnapshotsNothing(t *testing.T) {
	snap, err := files.NewSourceFiles(fakeFilesRoots{}).Read(t.Context(), "thread-1")

	require.NoError(t, err)
	assert.Empty(t, snap.Frames)
}
