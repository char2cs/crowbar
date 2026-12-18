package rename

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type Runners interface {
	ByRunner(
		runnerID string,
	) (
		runner session.Runner,
		ok bool,
	)
}
