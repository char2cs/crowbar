package identity

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

type Identities interface {
	Current(cwd string) Identity
	Actions() map[string]route.ActionFunc
}
