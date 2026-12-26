package staged

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type Deps struct {
	Holds            lease.Holds
	Ledger           ledger.Ledger
	Record           func(ctx context.Context, id string) (record.Record, error)
	SetSelection     func(ctx context.Context, id, model, effort string) error
	Target           func(ctx context.Context, threadID, providerID string) (submission.Target[*mapping.AliasDescriptor], error)
	Models           func(d *mapping.AliasDescriptor) []string
	Efforts          func(d *mapping.AliasDescriptor, model string) []string
	RequireAccepting func(ctx context.Context, threadID string) error
}
