package sender

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

type Deps struct {
	Holds            lease.Holds
	Record           func(ctx context.Context, id string) (record.Record, error)
	View             func(threadID string) (view table.View, ok bool)
	AwaitDormant     func(ctx context.Context, threadID string) (runner model.Runner, live bool, err error)
	ByThread         func(threadID string) (runner model.Runner, ok bool)
	Target           func(ctx context.Context, threadID, providerID string) (submission.Target[*mapping.AliasDescriptor], error)
	RequireFolder    func(dir string) error
	Replay           func(ctx context.Context, threadID, requestID, text string) (submission submission.Submission, done bool, err error)
	RequireIdle      func(ctx context.Context, threadID, runnerID string) error
	RequireNoPending func(ctx context.Context, threadID string) error
	Lead             func(ctx context.Context, sending submission.Request[*mapping.AliasDescriptor]) (string, error)
	SendTyped        func(ctx context.Context, sending submission.Request[*mapping.AliasDescriptor]) (submission submission.Submission, handled bool, err error)
	SendRelay        func(ctx context.Context, sending submission.Request[*mapping.AliasDescriptor]) (submission submission.Submission, handled bool, err error)
	Resolve          func(
		ctx context.Context,
		threadID string,
		providerID string,
		live model.Runner,
		d *mapping.AliasDescriptor,
	) (modeldelivery.Plan[*mapping.AliasDescriptor], error)
	Launch func(
		ctx context.Context,
		held lease.Hold,
		sending submission.Request[*mapping.AliasDescriptor],
		planned modeldelivery.Plan[*mapping.AliasDescriptor],
	) (submission.Submission, error)
}
