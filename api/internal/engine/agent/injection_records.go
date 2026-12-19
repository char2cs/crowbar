package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

type injectionRecords struct {
	injections *prompt.Injections
}

func (i injectionRecords) Record(
	runnerID string,
	documents ...string,
) {
	i.injections.RecordInjection(runnerID, documents...)
}

func (i injectionRecords) Forget(
	runnerID string,
) {
	i.injections.ForgetRunner(runnerID)
}
