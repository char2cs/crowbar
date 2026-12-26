package runner

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	runnerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/runner"
)

type Deps struct {
	Injector mcpinject.Injector
	Hook     deadletter.IngestHook
	Desk     *answer.Desk
	Lookup   runnerport.Lookup
	Owners   ledger.Owners
	Records  interface {
		Get(ctx context.Context, id string) (record.Record, error)
	}
	Tools interface {
		MCPEnabled(ctx context.Context, providerID string) (bool, error)
	}
}
