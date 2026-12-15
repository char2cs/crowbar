package decoration_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	decoration "github.com/char2cs/crowbar/extensions/git/internal/host/decorations"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

func TestBadgesSetPushesLeadBadgesOnTheFolderRow(t *testing.T) {
	source := fake.NewDecorations(fake.NewFaults())
	badges := decoration.NewBadges(tableOf(source))
	folder := fake.Target{Kind: fake.TargetFolder, ID: "f1"}
	icon := "lock-fill"
	requireEqual(t, badges.Set("f1", []lock.Badge{{Icon: icon, Lead: true}, {}}), nil)
	requireEqual(t, source.Get(folder, "row.badges"), []fake.Decoration{
		{Badge: &fake.Badge{Icon: &icon, Tone: "neutral", Lead: true}},
		{Badge: &fake.Badge{Tone: "neutral"}},
	})
}

func TestBadgesClearRemovesTheRowBadges(t *testing.T) {
	source := fake.NewDecorations(fake.NewFaults())
	badges := decoration.NewBadges(tableOf(source))
	folder := fake.Target{Kind: fake.TargetFolder, ID: "f1"}
	requireEqual(t, badges.Set("f1", []lock.Badge{{Lead: true}}), nil)
	requireEqual(t, badges.Clear("f1"), nil)
	requireEqual(t, len(source.Get(folder, "row.badges")), 0)
}
