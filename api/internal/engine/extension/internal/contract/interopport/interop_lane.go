package interopport

import (
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type InteropLane int

const (
	InteropUserLane InteropLane = iota
	InteropBackgroundLane
)

func LaneOf(
	source event.Origin,
) (
	lane InteropLane,
) {
	isUserLane := source.Kind() == event.OriginKindUser || source.Kind() == event.OriginKindAgent
	if isUserLane {
		return InteropUserLane
	}
	return InteropBackgroundLane
}
