package decoration_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	domaintarget "github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	domainview "github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	domaindecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	decorationfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/decoration"
	domainviewx "github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
)

func TestDecorateSetExpressesSubtitleBadgeAndChip(t *testing.T) {
	source := domaindecoration.NewDecorations(fault.NewFaults())
	decorations := decoration.NewDecorate(decorationfake.TableOf(source))
	text := "M"
	icon := "git-pull-request"
	action := "git.openReview"
	items := []domainview.Decoration{
		{Subtitle: &domainview.Subtitle{Segments: []domainview.Segment{{Text: "+3", Tone: domainview.TonePositive, Mono: true}}, Priority: 2}},
		{Badge: &domainview.Badge{Text: &text, Tone: domainview.ToneWarning, Compact: true}},
		{Chip: &domainview.Chip{Icon: &icon, Segments: []domainview.Segment{{Text: "-1", Tone: domainview.ToneNegative}}, Action: &action}},
	}
	target := domaintarget.Target{Kind: domaintarget.Folder, ID: "folder-1"}
	requireEqual(t, decorations.Set(target, "row.subtitle", items), nil)
	requireEqual(t, source.Get(domainviewx.Target{Kind: domainviewx.TargetFolder, ID: "folder-1"}, "row.subtitle"), []domaindecoration.Decoration{
		{Subtitle: &domainviewx.Subtitle{Segments: []domainviewx.Segment{{Text: "+3", Tone: "positive", Mono: true}}, Priority: 2}},
		{Badge: &domaindecoration.Badge{Text: &text, Tone: "warning", Compact: true}},
		{Chip: &domaindecoration.Chip{Icon: &icon, Segments: []domainviewx.Segment{{Text: "-1", Tone: "negative"}}, Action: &action}},
	})
}

func TestDecorateFullResultMapsToFullError(t *testing.T) {
	faults := fault.NewFaults()
	faults.Inject(fault.CallDecorationsSet, fault.NewError(fault.KindFull, "cap"), 1)
	decorations := decoration.NewDecorate(decorationfake.TableOf(domaindecoration.NewDecorations(faults)))
	target := domaintarget.Target{Kind: domaintarget.File, ID: "space-1", Path: "a.go"}
	err := decorations.Set(target, "row.badges", nil)
	var full decorate.FullError
	requireEqual(t, errors.As(err, &full), true)
	requireEqual(t, full.Target, target)
}

func TestNewDecorateClearsASurface(t *testing.T) {
	decorations := decoration.NewDecorate(decorationfake.TableOf(domaindecoration.NewDecorations(fault.NewFaults())))
	requireEqual(t, decorations.Clear(domaintarget.Target{Kind: domaintarget.Thread, ID: "t1"}, "s"), nil)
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
