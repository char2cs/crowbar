package decorationwire

import wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

type Subtitle struct {
	Segments []Segment `json:"segments"`
	Priority int32     `json:"priority"`
}

func FromSubtitle(
	subtitle wittypes.Subtitle,
) (
	wired Subtitle,
	err error,
) {
	segments, err := segmentsOf(subtitle.Segments)
	if err != nil {
		return wired, err
	}
	return Subtitle{Segments: segments, Priority: subtitle.Priority}, nil
}

func (s Subtitle) Wit() (
	subtitle wittypes.Subtitle,
	err error,
) {
	segments, err := witSegments(s.Segments)
	if err != nil {
		return subtitle, err
	}
	return wittypes.Subtitle{Segments: segments, Priority: s.Priority}, nil
}
