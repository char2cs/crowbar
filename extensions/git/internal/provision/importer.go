package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type Importer interface {
	Import(
		call guest.Call,
		request ImportRequest,
	) (
		key string,
		err error,
	)
}
