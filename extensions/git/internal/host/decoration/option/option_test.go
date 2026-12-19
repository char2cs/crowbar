package option_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/badge"
)

func TestOptionalFieldsAreAbsentWhenEmpty(t *testing.T) {
	source := fake.NewDecorations(fake.NewFaults())
	rootfix.RequireEqual(t, decoration.NewBadges(rootfix.TableOf(source)).Set("f1", []badge.Badge{{}}), nil)
	stored := source.Get(fake.Target{Kind: fake.TargetFolder, ID: "f1"}, "row.badges")
	rootfix.RequireEqual(t, stored[0].Badge.Icon, (*string)(nil))
	rootfix.RequireEqual(t, stored[0].Badge.Text, (*string)(nil))
}

func TestOptionalFieldsArePresentWhenSet(t *testing.T) {
	source := fake.NewDecorations(fake.NewFaults())
	icon := "lock-fill"
	rootfix.RequireEqual(t, decoration.NewBadges(rootfix.TableOf(source)).Set("f1", []badge.Badge{{Icon: icon}}), nil)
	stored := source.Get(fake.Target{Kind: fake.TargetFolder, ID: "f1"}, "row.badges")
	rootfix.RequireEqual(t, stored[0].Badge.Icon, &icon)
}
