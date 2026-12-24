package relay

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/injection"
)

type Retirer interface {
	Retire(
		runnerID string,
	)
}

type injectionRecords struct {
	injections injection.Registry
	retirer    Retirer
}

func NewInjectionRecords(
	injections injection.Registry,
	retirer Retirer,
) supplier.Injections {
	return injectionRecords{injections: injections, retirer: retirer}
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
	i.retirer.Retire(runnerID)
}
