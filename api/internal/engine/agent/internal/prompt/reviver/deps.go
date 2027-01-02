package reviver

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

type Deps struct {
	RequireEnabled func(ctx context.Context, providerID string) error
	RequireNotBusy func(ctx context.Context, threadID string) error
	Target         func(ctx context.Context, threadID, providerID string) (submission.Target[*mapping.AliasDescriptor], error)
	ByThread       func(threadID string) (runner model.Runner, ok bool)
	Resolve        func(
		ctx context.Context,
		threadID string,
		providerID string,
		live model.Runner,
		d *mapping.AliasDescriptor,
	) (modeldelivery.Plan[*mapping.AliasDescriptor], error)
	Lead   func(ctx context.Context, sending submission.Request[*mapping.AliasDescriptor]) (string, error)
	Launch func(
		ctx context.Context,
		held lease.Hold,
		sending submission.Request[*mapping.AliasDescriptor],
		planned modeldelivery.Plan[*mapping.AliasDescriptor],
	) (submission.Submission, error)
}
