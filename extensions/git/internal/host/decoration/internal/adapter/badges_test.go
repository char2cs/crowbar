package adapter_test

import (
	"testing"

	badge "github.com/char2cs/crowbar/extensions/git/internal/lock/badge"

	domaindecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	decorationfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/adapter"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
)

func TestBadgesSetPushesLeadBadgesOnTheFolderRow(t *testing.T) {
	source := domaindecoration.NewDecorations(fault.NewFaults())
	badges := adapter.Badges{Store: surface.Client{Imports: decorationfake.TableOf(source)}}
	folder := view.Target{Kind: view.TargetFolder, ID: "f1"}
	icon := "lock-fill"
	requireEqual(t, badges.Set("f1", []badge.Badge{{Icon: icon, Lead: true}, {}}), nil)
	requireEqual(t, source.Get(folder, "row.badges"), []domaindecoration.Decoration{
		{Badge: &domaindecoration.Badge{Icon: &icon, Tone: "neutral", Lead: true}},
		{Badge: &domaindecoration.Badge{Tone: "neutral"}},
	})
}

func TestBadgesClearRemovesTheRowBadges(t *testing.T) {
	source := domaindecoration.NewDecorations(fault.NewFaults())
	badges := adapter.Badges{Store: surface.Client{Imports: decorationfake.TableOf(source)}}
	folder := view.Target{Kind: view.TargetFolder, ID: "f1"}
	requireEqual(t, badges.Set("f1", []badge.Badge{{Lead: true}}), nil)
	requireEqual(t, badges.Clear("f1"), nil)
	requireEqual(t, len(source.Get(folder, "row.badges")), 0)
}
