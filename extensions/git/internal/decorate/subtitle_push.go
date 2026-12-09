package decorate

import "strconv"

func (s *Service) pushSubtitle(checkout Checkout) error {
	target := Target{Kind: TargetFolder, ID: checkout.Folder}
	return s.set(target, surfaceSubtitle, subtitleOf(checkout))
}

func subtitleOf(checkout Checkout) (items []Decoration) {
	segments := subtitleSegments(checkout)
	if len(segments) == 0 {
		return nil
	}
	return append(items, Decoration{Subtitle: &Subtitle{Segments: segments}})
}

func subtitleSegments(checkout Checkout) (segments []Segment) {
	if checkout.Place.Branch != "" {
		segments = append(segments, Segment{Text: checkout.Place.Branch, Tone: ToneMuted, Mono: true})
	}
	if checkout.Added > 0 {
		segments = append(segments, Segment{Text: "+" + strconv.Itoa(checkout.Added), Tone: TonePositive, Mono: true})
	}
	if checkout.Deleted > 0 {
		segments = append(segments, Segment{Text: "-" + strconv.Itoa(checkout.Deleted), Tone: ToneNegative, Mono: true})
	}
	return segments
}
