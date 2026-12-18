package persist_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/decorationtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persist/persisttest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func seedMixed(
	t *testing.T,
	g persisttest.GormRig,
) {
	t.Helper()
	g.Set(t, persisttest.Badge(decorationtest.GitOwner, "f1"), `{}`)
	g.Set(t, persisttest.Badge(decorationtest.GitOwner, "f2"), `{}`)
	g.Set(t, fileKey(decorationtest.GitOwner, "a.go"), `{}`)
	g.Set(t, persisttest.Badge(decorationtest.Other, "f2"), `{}`)
}

func TestGormDeleteTargetDropsEverySurfaceOfThatTarget(t *testing.T) {
	g := persisttest.NewGormRig(t)
	seedMixed(t, g)
	target := subject.Target{Kind: subject.TargetFolder, ID: "f1"}

	require.NoError(t, g.Store.DeleteTarget(context.Background(), decorationtest.SpaceOne, target))

	require.ElementsMatch(
		t,
		[]subject.Key{persisttest.Badge(decorationtest.GitOwner, "f2"), fileKey(decorationtest.GitOwner, "a.go"), persisttest.Badge(decorationtest.Other, "f2")},
		g.Keys(t),
	)
}

func TestGormCloseSpaceDropsOnlyFileTargets(t *testing.T) {
	g := persisttest.NewGormRig(t)
	seedMixed(t, g)

	require.NoError(t, g.Store.CloseSpace(context.Background(), decorationtest.SpaceOne))

	require.ElementsMatch(
		t,
		[]subject.Key{persisttest.Badge(decorationtest.GitOwner, "f1"), persisttest.Badge(decorationtest.GitOwner, "f2"), persisttest.Badge(decorationtest.Other, "f2")},
		g.Keys(t),
	)
}

func TestGormDeleteExtensionDropsThatOwnerEverywhere(t *testing.T) {
	g := persisttest.NewGormRig(t)
	seedMixed(t, g)

	require.NoError(t, g.Store.DeleteExtension(context.Background(), decorationtest.GitOwner))

	require.Equal(t, []subject.Key{persisttest.Badge(decorationtest.Other, "f2")}, g.Keys(t))
}

func TestGormSnapshotIsScopedToItsSpace(t *testing.T) {
	g := persisttest.NewGormRig(t)
	seedMixed(t, g)
	g.Set(t, decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceTwo, subject.TargetFolder, "f9", "row.badges"), `{}`)

	require.Len(t, g.Keys(t), 4)
}
