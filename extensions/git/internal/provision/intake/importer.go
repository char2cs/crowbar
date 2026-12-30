package intake

import (
	"github.com/char2cs/crowbar/extensions/guest/invocation"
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
