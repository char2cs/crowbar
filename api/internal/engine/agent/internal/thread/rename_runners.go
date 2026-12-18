package thread

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type RenameRunners interface {
	ByRunner(
		runnerID string,
	) (
		runner session.Runner,
		ok bool,
	)
}
