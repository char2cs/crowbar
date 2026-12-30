package identity

import (
	"github.com/char2cs/crowbar/extensions/guest/route"
)

type Identities interface {
	Current(cwd string) Identity
	Actions() map[string]route.ActionFunc
}
