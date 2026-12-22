package schedule

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

type Service interface {
	Events() map[string]route.EventFunc
	Timer(
		space string,
		id string,
	) error
	SpaceOpened(space string) error
}
