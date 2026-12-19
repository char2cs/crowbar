package retry

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
)

type Retrier struct {
	*lifecycle.Session
}
