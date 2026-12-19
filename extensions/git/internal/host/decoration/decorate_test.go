package decoration_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/fixture/rootfix"
)

func TestDecorateSetExpressesSubtitleBadgeAndChip(t *testing.T) {
	source := fake.NewDecorations(fake.NewFaults())
	decorations := decoration.NewDecorate(rootfix.TableOf(source))
	text := "M"
	icon := "git-pull-request"
	action := "git.openReview"
	items := []decorate.Decoration{
		{Subtitle: &decorate.Subtitle{Segments: []decorate.Segment{{Text: "+3", Tone: decorate.TonePositive, Mono: true}}, Priority: 2}},
		{Badge: &decorate.Badge{Text: &text, Tone: decorate.ToneWarning, Compact: true}},
		{Chip: &decorate.Chip{Icon: &icon, Segments: []decorate.Segment{{Text: "-1", Tone: decorate.ToneNegative}}, Action: &action}},
	}
	target := decorate.Target{Kind: decorate.TargetFolder, ID: "folder-1"}
	rootfix.RequireEqual(t, decorations.Set(target, "row.subtitle", items), nil)
	rootfix.RequireEqual(t, source.Get(fake.Target{Kind: fake.TargetFolder, ID: "folder-1"}, "row.subtitle"), []fake.Decoration{
		{Subtitle: &fake.Subtitle{Segments: []fake.Segment{{Text: "+3", Tone: "positive", Mono: true}}, Priority: 2}},
		{Badge: &fake.Badge{Text: &text, Tone: "warning", Compact: true}},
		{Chip: &fake.Chip{Icon: &icon, Segments: []fake.Segment{{Text: "-1", Tone: "negative"}}, Action: &action}},
	})
}

func TestDecorateFullResultMapsToFullError(t *testing.T) {
	faults := fake.NewFaults()
	faults.Inject(fake.CallDecorationsSet, fake.NewError(fake.KindFull, "cap"), 1)
	decorations := decoration.NewDecorate(rootfix.TableOf(fake.NewDecorations(faults)))
	target := decorate.Target{Kind: decorate.TargetFile, ID: "space-1", Path: "a.go"}
	err := decorations.Set(target, "row.badges", nil)
	var full decorate.FullError
	rootfix.RequireEqual(t, errors.As(err, &full), true)
	rootfix.RequireEqual(t, full.Target, target)
}
