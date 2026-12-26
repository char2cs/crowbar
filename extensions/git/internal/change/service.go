package change

import (
	changepayload "github.com/char2cs/crowbar/extensions/git/internal/change/payload"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

type Service interface {
	Actions() map[string]route.ActionFunc
	Read(req Request) (
		payload changepayload.Payload,
		err error,
	)
}
