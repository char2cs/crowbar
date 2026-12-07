package command_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestWriter_SetIgnorePatternsReplacesAndDetachDropsThem(t *testing.T) {
	ctx := context.Background()
	w := openWriter(t)
	_, err := w.writer.Upsert(ctx, command.OwnerUpsert{
		Space: testSpace,
		Owner: extensionOwner(t, gitOwner),
		Key:   "key",
		ID:    "own",
		Spec:  command.OwnerSpec{Path: "/src/crowbar", State: folder.Ready()},
		Paths: allowedPaths{"/src/crowbar": true},
	})
	require.NoError(t, err)
	set := func(patterns ...string) {
		_, err := w.writer.SetIgnorePatterns(ctx, command.IgnoreSet{
			Space:    testSpace,
			Owner:    extensionOwner(t, gitOwner),
			ID:       "own",
			Patterns: patterns,
			Paths:    allowedPaths{"/src/crowbar": true},
		})
		require.NoError(t, err)
	}

	set("build/", "dist/")
	set("dist/")

	held, err := w.rows.Get(ctx, testSpace)
	require.NoError(t, err)
	assert.Equal(t, map[string][]string{"own": {"dist/"}}, held.Ignore)

	_, err = w.writer.Detach(ctx, testSpace, "own")
	require.NoError(t, err)

	held, err = w.rows.Get(ctx, testSpace)
	require.NoError(t, err)
	assert.Empty(t, held.Ignore)
}
