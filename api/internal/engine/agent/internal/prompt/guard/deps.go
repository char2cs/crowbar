package guard

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type Deps struct {
	Ledger   ledgerport.Ledger
	ByThread func(threadID string) (model.Runner, bool)
	ByRunner func(runnerID string) (model.Runner, bool)
	Orphaned func(ctx context.Context, threadID string) (ledger.State, error)
	AtWork   func(d *mapping.AliasDescriptor, sessionID string) bool
	Commands func(ctx context.Context, threadID string)
	Target   func(ctx context.Context, threadID, providerID string) (submission.Target[*mapping.AliasDescriptor], error)
	Prior    func(st ledger.State, requestID, text string) (prompt.Prompt, bool, error)
}
