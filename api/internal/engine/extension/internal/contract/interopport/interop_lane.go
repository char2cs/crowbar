package interopport

import (
	"github.com/char2cs/crowbar/api/internal/domain/origin"
)

type InteropLane int

const (
	InteropUserLane InteropLane = iota
	InteropBackgroundLane
)

func LaneOf(
	source origin.Origin,
) (
	lane InteropLane,
) {
	isUserLane := source.Kind() == origin.KindUser || source.Kind() == origin.KindAgent
	if isUserLane {
		return InteropUserLane
	}
	return InteropBackgroundLane
}
