package decorate

import (
	"strconv"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate/checkout"
	decoratetarget "github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
)

func (s *decorator) pushSubtitle(current checkout.Checkout) error {
	target := decoratetarget.Target{Kind: decoratetarget.Folder, ID: current.Folder}
	return s.set(target, decoratetarget.SurfaceSubtitle, subtitleOf(current))
}

func subtitleOf(current checkout.Checkout) (items []view.Decoration) {
	segments := subtitleSegments(current)
	if len(segments) == 0 {
		return nil
	}
	return append(items, view.Decoration{Subtitle: &view.Subtitle{Segments: segments}})
}

func subtitleSegments(current checkout.Checkout) (segments []view.Segment) {
	counted := current.Added > 0 || current.Deleted > 0
	repeated := current.Place.Branch == current.Title && !counted
	if current.Place.Branch != "" && !repeated {
		segments = append(segments, view.Segment{Text: current.Place.Branch, Tone: view.ToneMuted, Mono: true})
	}
	if current.Added > 0 {
		segments = append(segments, view.Segment{Text: "+" + strconv.Itoa(current.Added), Tone: view.TonePositive, Mono: true})
	}
	if current.Deleted > 0 {
		segments = append(segments, view.Segment{Text: "-" + strconv.Itoa(current.Deleted), Tone: view.ToneNegative, Mono: true})
	}
	return segments
}
