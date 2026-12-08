package contract

import "github.com/char2cs/crowbar/api/internal/domain"

type InteropLane int

const (
	InteropUserLane InteropLane = iota
	InteropBackgroundLane
)

func LaneOf(
	origin domain.Origin,
) (
	lane InteropLane,
) {
	isUserLane := origin.Kind() == domain.OriginKindUser || origin.Kind() == domain.OriginKindAgent
	if isUserLane {
		return InteropUserLane
	}
	return InteropBackgroundLane
}
