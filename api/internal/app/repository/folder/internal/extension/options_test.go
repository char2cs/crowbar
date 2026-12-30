package extension_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/option"
	domainowned "github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	extensionfolder "github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
)

var _ extensionfolder.OptionsSetter = (*extension.Options)(nil)

func TestExtensionOptions_OutliveALaterUpsert(t *testing.T) {
	ctx := context.Background()
	repo := Seeded(t, Roots{})
	options := option.Options{NewestFirst: true, Folded: true}

	require.NoError(t, repo.Extension.Options.SetOptions(ctx, Extension, Space, RepoKey, options))
	_, err := repo.Extension.Folders.Upsert(ctx, Extension, domainowned.Spec{
		SpaceID: Space, Key: RepoKey, Path: RepoPath, State: domainfolder.Ready(),
	}, 0)
	require.NoError(t, err)

	stored, found, err := repo.Extension.Folders.ByKey(ctx, Extension, Space, RepoKey)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, options, stored.Options)
}

func TestExtensionOptions_ARowUnderANewestFirstOneGoesAboveTheOlderOnes(t *testing.T) {
	ctx := context.Background()
	repo := Seeded(t, Roots{})
	require.NoError(t, repo.Extension.Options.SetOptions(ctx, Extension, Space, RepoKey, option.Options{NewestFirst: true}))

	for _, key := range []domainfolder.Key{"first", "second"} {
		_, err := repo.Extension.Folders.Upsert(ctx, Extension, domainowned.Spec{
			SpaceID: Space, Key: key, Parent: RepoKey, State: domainfolder.Ready(),
		}, 0)
		require.NoError(t, err)
	}

	held, err := repo.Tree(ctx, Space)
	require.NoError(t, err)
	parent, _ := held.Tree.Owned(Owner(t), RepoKey)
	var keys []string
	for _, row := range held.Tree.Children(parent.ID) {
		if stored, isRow := held.Tree.Folder(row.ID); isRow && stored.OwnerKey != "" {
			keys = append(keys, stored.OwnerKey)
		}
	}
	assert.Equal(t, []string{"second", "first"}, keys)
}

func TestExtensionOptions_AnUnknownKeyIsRefused(t *testing.T) {
	repo := Seeded(t, Roots{})

	err := repo.Extension.Options.SetOptions(context.Background(), Extension, Space, "nowhere", option.Options{})

	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}
