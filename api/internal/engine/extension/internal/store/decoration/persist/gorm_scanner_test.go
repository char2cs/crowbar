package persist_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func seedMixed(
	t *testing.T,
	g gormRig,
) {
	t.Helper()
	g.Set(t, Badge(GitOwner, "f1"), `{}`)
	g.Set(t, Badge(GitOwner, "f2"), `{}`)
	g.Set(t, fileKey(GitOwner, "a.go"), `{}`)
	g.Set(t, Badge(Other, "f2"), `{}`)
}

func TestGormDeleteTargetDropsEverySurfaceOfThatTarget(t *testing.T) {
	g := NewGormRig(t)
	seedMixed(t, g)
	target := subject.Target{Kind: subject.TargetFolder, ID: "f1"}

	require.NoError(t, g.Store.DeleteTarget(context.Background(), SpaceOne, target))

	require.ElementsMatch(
		t,
		[]subject.Key{Badge(GitOwner, "f2"), fileKey(GitOwner, "a.go"), Badge(Other, "f2")},
		g.Keys(t),
	)
}

func TestGormCloseSpaceDropsOnlyFileTargets(t *testing.T) {
	g := NewGormRig(t)
	seedMixed(t, g)

	require.NoError(t, g.Store.CloseSpace(context.Background(), SpaceOne))

	require.ElementsMatch(
		t,
		[]subject.Key{Badge(GitOwner, "f1"), Badge(GitOwner, "f2"), Badge(Other, "f2")},
		g.Keys(t),
	)
}

func TestGormDeleteExtensionDropsThatOwnerEverywhere(t *testing.T) {
	g := NewGormRig(t)
	seedMixed(t, g)

	require.NoError(t, g.Store.DeleteExtension(context.Background(), GitOwner))

	require.Equal(t, []subject.Key{Badge(Other, "f2")}, g.Keys(t))
}

func TestGormSnapshotIsScopedToItsSpace(t *testing.T) {
	g := NewGormRig(t)
	seedMixed(t, g)
	g.Set(t, KeyOf(GitOwner, SpaceTwo, subject.TargetFolder, "f9", "row.badges"), `{}`)

	require.Len(t, g.Keys(t), 4)
}
