package relay

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/injection"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type injectionRecords struct {
	injections injection.Registry
	injector   mcpinject.Injector
	owners     ledgerport.Owners
}

func NewInjectionRecords(
	injections injection.Registry,
	injector mcpinject.Injector,
	owners ledgerport.Owners,
) supplier.Injections {
	return injectionRecords{injections: injections, injector: injector, owners: owners}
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
	ctx := context.Background()
	for _, relayID := range i.injector.Retire(runnerID) {
		unbindUnless(ctx, i.owners, i.injector, relayID, "")
	}
}
