package persist_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func (g gormRig) seedMixed(
	t *testing.T,
) {
	t.Helper()
	g.set(t, badge(gitOwner, "f1"), `{}`)
	g.set(t, badge(gitOwner, "f2"), `{}`)
	g.set(t, fileKey(gitOwner, "a.go"), `{}`)
	g.set(t, badge(other, "f2"), `{}`)
}

func TestGormDeleteTargetDropsEverySurfaceOfThatTarget(t *testing.T) {
	g := newGormRig(t)
	g.seedMixed(t)
	target := subject.Target{Kind: subject.TargetFolder, ID: "f1"}

	require.NoError(t, g.store.Removing.DeleteTarget(context.Background(), spaceOne, target))

	require.ElementsMatch(
		t,
		[]subject.Key{badge(gitOwner, "f2"), fileKey(gitOwner, "a.go"), badge(other, "f2")},
		g.keys(t),
	)
}

func TestGormCloseSpaceDropsOnlyFileTargets(t *testing.T) {
	g := newGormRig(t)
	g.seedMixed(t)

	require.NoError(t, g.store.Revisions.CloseSpace(context.Background(), spaceOne))

	require.ElementsMatch(
		t,
		[]subject.Key{badge(gitOwner, "f1"), badge(gitOwner, "f2"), badge(other, "f2")},
		g.keys(t),
	)
}

func TestGormDeleteExtensionDropsThatOwnerEverywhere(t *testing.T) {
	g := newGormRig(t)
	g.seedMixed(t)

	require.NoError(t, g.store.Removing.DeleteExtension(context.Background(), gitOwner))

	require.Equal(t, []subject.Key{badge(other, "f2")}, g.keys(t))
}

func TestGormSnapshotIsScopedToItsSpace(t *testing.T) {
	g := newGormRig(t)
	g.seedMixed(t)
	g.set(t, keyOf(gitOwner, spaceTwo, subject.TargetFolder, "f9", "row.badges"), `{}`)

	require.Len(t, g.keys(t), 4)
}
