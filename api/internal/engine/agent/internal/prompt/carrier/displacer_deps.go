package carrier

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type DisplacerDeps struct {
	Ledger        ledger.Ledger
	ByThread      func(threadID string) (runner model.Runner, ok bool)
	InTurnOrder   func(threadID string, run func())
	MarkDisplaced func(threadID string)
	QuitOutgoing  func(ctx context.Context, threadID string) error
	RequireIdle   func(ctx context.Context, threadID, runnerID string) error
	Resolve       func(
		ctx context.Context,
		threadID string,
		providerID string,
		live model.Runner,
		d *mapping.AliasDescriptor,
	) (modeldelivery.Plan[*mapping.AliasDescriptor], error)
}
