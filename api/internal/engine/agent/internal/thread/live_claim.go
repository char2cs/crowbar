package thread

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type LiveClaim[X any] struct {
	Runner  session.Runner
	Started bool
	Cause   string
	Exit    X
}
