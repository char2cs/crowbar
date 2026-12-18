package retry

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/perform"
)

type Retrier struct {
	*perform.Executor
}
