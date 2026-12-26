package slot

import (
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type Lane int

const (
	Background Lane = iota
	Foreground
)

func LaneOf(
	source event.Origin,
) (
	lane Lane,
) {
	if source.Kind() == event.OriginKindUser || source.Kind() == event.OriginKindAgent {
		return Foreground
	}
	return Background
}
