package intake

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

type Importer interface {
	Import(
		call invocation.Call,
		request ImportRequest,
	) (
		key string,
		err error,
	)
}
