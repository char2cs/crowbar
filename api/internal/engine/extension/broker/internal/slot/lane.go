package slot

import (
	"github.com/char2cs/crowbar/api/internal/domain/origin"
)

type Lane int

const (
	Background Lane = iota
	Foreground
)

func LaneOf(
	source origin.Origin,
) (
	lane Lane,
) {
	if source.Kind() == origin.OriginKindUser || source.Kind() == origin.OriginKindAgent {
		return Foreground
	}
	return Background
}
