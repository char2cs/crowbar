package relay

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/injection"
)

type injectionRecords struct {
	injections injection.Registry
}

func NewInjectionRecords(
	injections injection.Registry,
) supplier.Injections {
	return injectionRecords{injections: injections}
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
