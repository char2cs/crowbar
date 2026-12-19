package thread

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type RenameRunners interface {
	ByRunner(
		runnerID string,
	) (
		runner model.Runner,
		ok bool,
	)
}
