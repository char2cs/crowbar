package decoration_test

import (
	"testing"

	domaindecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/badge"
)

func TestBadgesSetPushesLeadBadgesOnTheFolderRow(t *testing.T) {
	source := domaindecoration.NewDecorations(fault.NewFaults())
	badges := decoration.NewBadges(rootfix.TableOf(source))
	folder := view.Target{Kind: view.TargetFolder, ID: "f1"}
	icon := "lock-fill"
	rootfix.RequireEqual(t, badges.Set("f1", []badge.Badge{{Icon: icon, Lead: true}, {}}), nil)
	rootfix.RequireEqual(t, source.Get(folder, "row.badges"), []domaindecoration.Decoration{
		{Badge: &domaindecoration.Badge{Icon: &icon, Tone: "neutral", Lead: true}},
		{Badge: &domaindecoration.Badge{Tone: "neutral"}},
	})
}

func TestBadgesClearRemovesTheRowBadges(t *testing.T) {
	source := domaindecoration.NewDecorations(fault.NewFaults())
	badges := decoration.NewBadges(rootfix.TableOf(source))
	folder := view.Target{Kind: view.TargetFolder, ID: "f1"}
	rootfix.RequireEqual(t, badges.Set("f1", []badge.Badge{{Lead: true}}), nil)
	rootfix.RequireEqual(t, badges.Clear("f1"), nil)
	rootfix.RequireEqual(t, len(source.Get(folder, "row.badges")), 0)
}
