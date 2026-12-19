package retry

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/perform"
)

type Retrier struct {
	*perform.Executor
}
