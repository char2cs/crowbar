package guard

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type Admission interface {
	TakesWhileWorking(
		st ledger.State,
		live model.Runner,
		d *mapping.AliasDescriptor,
	) bool
	RequireIdle(
		ctx context.Context,
		threadID string,
		runnerID string,
	) error
	RequireAccepting(
		ctx context.Context,
		threadID string,
	) error
	RequireNotBusy(
		ctx context.Context,
		threadID string,
	) error
}
