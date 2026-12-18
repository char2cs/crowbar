package decorate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/checkout"
	decoratetarget "github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	"strconv"
)

func (s *Service) pushSubtitle(checkout checkout.Checkout) error {
	target := decoratetarget.Target{Kind: decoratetarget.TargetFolder, ID: checkout.Folder}
	return s.set(target, decoratetarget.SurfaceSubtitle, subtitleOf(checkout))
}

func subtitleOf(checkout checkout.Checkout) (items []view.Decoration) {
	segments := subtitleSegments(checkout)
	if len(segments) == 0 {
		return nil
	}
	return append(items, view.Decoration{Subtitle: &view.Subtitle{Segments: segments}})
}

func subtitleSegments(checkout checkout.Checkout) (segments []view.Segment) {
	if checkout.Place.Branch != "" {
		segments = append(segments, view.Segment{Text: checkout.Place.Branch, Tone: view.ToneMuted, Mono: true})
	}
	if checkout.Added > 0 {
		segments = append(segments, view.Segment{Text: "+" + strconv.Itoa(checkout.Added), Tone: view.TonePositive, Mono: true})
	}
	if checkout.Deleted > 0 {
		segments = append(segments, view.Segment{Text: "-" + strconv.Itoa(checkout.Deleted), Tone: view.ToneNegative, Mono: true})
	}
	return segments
}
