package carrier

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

type Deps struct {
	BeginLaunch func(runnerID string) (end func())
	ByRunner    func(runnerID string) (runner model.Runner, ok bool)
	Connected   func(runnerID string) bool
	Spawn       func(ctx context.Context, threadID, providerID string, in modeldelivery.SpawnInput) (runnerID string, err error)
	Record      func(ctx context.Context, entry ledger.Entry) (note string, err error)
	Fail        func(ctx context.Context, threadID, requestID string, cause error) error
	Displace    func(
		ctx context.Context,
		held lease.Hold,
		sending submission.Request[*mapping.AliasDescriptor],
		planned modeldelivery.Plan[*mapping.AliasDescriptor],
	) (modeldelivery.Plan[*mapping.AliasDescriptor], error)
	Resolve func(
		ctx context.Context,
		threadID string,
		providerID string,
		live model.Runner,
		d *mapping.AliasDescriptor,
	) (modeldelivery.Plan[*mapping.AliasDescriptor], error)
}
