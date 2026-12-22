package option_test

import (
	"reflect"
	"testing"

	badge "github.com/char2cs/crowbar/extensions/git/internal/lock/badge"

	decorationfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/decoration"
	decorationlock "github.com/char2cs/crowbar/extensions/git/internal/host/decoration/lock"
	domaindecoration "github.com/char2cs/crowbar/extensions/git/tests/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/view"
)

func TestOptionalFieldsAreAbsentWhenEmpty(t *testing.T) {
	source := domaindecoration.NewDecorations(fault.NewFaults())
	requireEqual(t, decorationlock.NewBadges(decorationfake.TableOf(source)).Set("f1", []badge.Badge{{}}), nil)
	stored := source.Get(view.Target{Kind: view.TargetFolder, ID: "f1"}, "row.badges")
	requireEqual(t, stored[0].Badge.Icon, (*string)(nil))
	requireEqual(t, stored[0].Badge.Text, (*string)(nil))
}

func TestOptionalFieldsArePresentWhenSet(t *testing.T) {
	source := domaindecoration.NewDecorations(fault.NewFaults())
	icon := "lock-fill"
	requireEqual(t, decorationlock.NewBadges(decorationfake.TableOf(source)).Set("f1", []badge.Badge{{Icon: icon}}), nil)
	stored := source.Get(view.Target{Kind: view.TargetFolder, ID: "f1"}, "row.badges")
	requireEqual(t, stored[0].Badge.Icon, &icon)
}

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}
