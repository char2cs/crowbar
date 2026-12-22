package contract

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
	isUserLane := source.Kind() == origin.OriginKindUser || source.Kind() == origin.OriginKindAgent
	if isUserLane {
		return InteropUserLane
	}
	return InteropBackgroundLane
}
