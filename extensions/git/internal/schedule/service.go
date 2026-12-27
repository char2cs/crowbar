package schedule

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

type Service interface {
	Events() map[string]route.EventFunc
	SpaceOpened(space string) error
}
