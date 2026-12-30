package checkout

import (
	"github.com/char2cs/crowbar/extensions/guest/route"
	"github.com/char2cs/crowbar/extensions/guest/slot"
)

type Service interface {
	Serves() map[slot.ServeKey]route.ServeFunc
}
