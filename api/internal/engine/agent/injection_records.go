package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/injection"
)

type injectionRecords struct {
	injections *injection.Registry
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
