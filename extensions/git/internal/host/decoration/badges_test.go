package decoration_test

import (
	"testing"

	badge "github.com/char2cs/crowbar/extensions/git/internal/lock/badge"

	domaindecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	decorationfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
)

func TestNewBadgesPushesTheBadgesOnTheFolderRow(t *testing.T) {
	source := domaindecoration.NewDecorations(fault.NewFaults())
	badges := decoration.NewBadges(decorationfake.TableOf(source))
	requireEqual(t, badges.Set("f1", []badge.Badge{{Lead: true}}), nil)
	requireEqual(t, len(source.Get(view.Target{Kind: view.TargetFolder, ID: "f1"}, "row.badges")), 1)
}
