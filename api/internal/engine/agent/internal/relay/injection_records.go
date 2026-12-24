package relay

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/injection"
)

type injectionRecords struct {
	injections injection.Registry
	injector   mcpinject.Injector
}

func NewInjectionRecords(
	injections injection.Registry,
	injector mcpinject.Injector,
) supplier.Injections {
	return injectionRecords{injections: injections, injector: injector}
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
	i.injector.Retire(runnerID)
}
