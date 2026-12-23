package decorationwire

import (
	"fmt"

	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	unnamedTone = "decoration tone %d has no name"
	unknownTone = "decoration tone %q is unknown"
)

type Segment struct {
	Text string `json:"text"`
	Tone string `json:"tone"`
	Mono bool   `json:"mono"`
}

func segmentOf(
	segment wittypes.Segment,
) (
	wired Segment,
	err error,
) {
	tone, err := toneName(segment.Tone)
	if err != nil {
		return wired, err
	}
	return Segment{Text: segment.Text, Tone: tone, Mono: segment.Mono}, nil
}

func (s Segment) Wit() (
	segment wittypes.Segment,
	err error,
) {
	tone, err := toneValue(s.Tone)
	if err != nil {
		return segment, err
	}
	return wittypes.Segment{Text: s.Text, Tone: tone, Mono: s.Mono}, nil
}

func toneName(
	tone wittypes.Tone,
) (
	name string,
	err error,
) {
	name, found := toneNames()[tone]
	if !found {
		return "", fmt.Errorf(unnamedTone, tone)
	}
	return name, nil
}

func toneValue(
	name string,
) (
	tone wittypes.Tone,
	err error,
) {
	for tone, known := range toneNames() {
		if known == name {
			return tone, nil
		}
	}
	return tone, fmt.Errorf(unknownTone, name)
}

func toneNames() map[wittypes.Tone]string {
	return map[wittypes.Tone]string{
		wittypes.ToneNeutral:  "neutral",
		wittypes.ToneMuted:    "muted",
		wittypes.TonePositive: "positive",
		wittypes.ToneNegative: "negative",
		wittypes.ToneWarning:  "warning",
		wittypes.ToneAccent:   "accent",
	}
}

func segmentsOf(
	segments []wittypes.Segment,
) (
	wired []Segment,
	err error,
) {
	wired = make([]Segment, 0, len(segments))
	for _, segment := range segments {
		one, err := segmentOf(segment)
		if err != nil {
			return nil, err
		}
		wired = append(wired, one)
	}
	return wired, nil
}

func witSegments(
	wired []Segment,
) (
	segments []wittypes.Segment,
	err error,
) {
	segments = make([]wittypes.Segment, 0, len(wired))
	for _, one := range wired {
		segment, err := one.Wit()
		if err != nil {
			return nil, err
		}
		segments = append(segments, segment)
	}
	return segments, nil
}
