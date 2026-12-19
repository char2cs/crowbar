package slot

import (
	"github.com/char2cs/crowbar/api/internal/domain"
)

type Lane int

const (
	Background Lane = iota
	Foreground
)

func LaneOf(
	origin domain.Origin,
) (
	lane Lane,
) {
	if origin.Kind() == domain.OriginKindUser || origin.Kind() == domain.OriginKindAgent {
		return Foreground
	}
	return Background
}
