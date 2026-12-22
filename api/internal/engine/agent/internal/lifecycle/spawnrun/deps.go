package spawnrun

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
)

type Deps struct {
	Holds       lease.Holds
	Phases      progress.Phases
	Records     supplier.Records
	Providers   supplier.Providers
	Descriptors supplier.Descriptors
	Prepare     func(ctx context.Context, threadID, providerID, runnerID string, in step.Input) (flow.Prepared, error)
	Assemble    func(ctx context.Context, prepared flow.Prepared) (flow.Assembled, error)
	Launch      func(ctx context.Context, prepared flow.Prepared, assembled flow.Assembled) (string, error)
	Failure     func(ctx context.Context, threadID, runnerID string, spawnErr error)
}
