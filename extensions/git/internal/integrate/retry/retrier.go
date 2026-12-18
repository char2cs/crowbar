package retry

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/lifecycle"
)

type Retrier struct {
	*lifecycle.Session
}
