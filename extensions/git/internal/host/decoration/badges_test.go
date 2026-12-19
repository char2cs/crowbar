package decoration_test

import (
	"testing"

	fakedecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	decoration "github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

func TestBadgesSetPushesLeadBadgesOnTheFolderRow(t *testing.T) {
	source := fakedecoration.NewDecorations(fault.NewFaults())
	badges := decoration.NewBadges(tableOf(source))
	folder := view.Target{Kind: view.TargetFolder, ID: "f1"}
	icon := "lock-fill"
	requireEqual(t, badges.Set("f1", []lock.Badge{{Icon: icon, Lead: true}, {}}), nil)
	requireEqual(t, source.Get(folder, "row.badges"), []fakedecoration.Decoration{
		{Badge: &fakedecoration.Badge{Icon: &icon, Tone: "neutral", Lead: true}},
		{Badge: &fakedecoration.Badge{Tone: "neutral"}},
	})
}

func TestBadgesClearRemovesTheRowBadges(t *testing.T) {
	source := fakedecoration.NewDecorations(fault.NewFaults())
	badges := decoration.NewBadges(tableOf(source))
	folder := view.Target{Kind: view.TargetFolder, ID: "f1"}
	requireEqual(t, badges.Set("f1", []lock.Badge{{Lead: true}}), nil)
	requireEqual(t, badges.Clear("f1"), nil)
	requireEqual(t, len(source.Get(folder, "row.badges")), 0)
}
