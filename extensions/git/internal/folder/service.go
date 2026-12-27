package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

type Service interface {
	Events() map[string]route.EventFunc
	Refresh(
		space string,
		key string,
	) error
	Revisit(
		space string,
		key string,
	) error
}
