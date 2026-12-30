package lock

import (
	"github.com/char2cs/crowbar/extensions/guest/route"
)

type Actions interface {
	Actions() map[string]route.ActionFunc
}
