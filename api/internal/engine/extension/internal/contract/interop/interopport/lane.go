package interopport

import "github.com/char2cs/crowbar/api/internal/domain"

type Lane int

const (
	UserLane Lane = iota
	BackgroundLane
)

func LaneOf(
	origin domain.Origin,
) (
	lane Lane,
) {
	isUserLane := origin.Kind() == domain.OriginKindUser || origin.Kind() == domain.OriginKindAgent
	if isUserLane {
		return UserLane
	}
	return BackgroundLane
}
