package edit

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/native"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/creator"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

type Deps struct {
	Thread interface {
		Create(ctx context.Context, spec creator.Spec) (record.Record, error)
		Start(ctx context.Context, id string) (record.Record, error)
		Fail(ctx context.Context, id, reason string) (record.Record, error)
		Retry(ctx context.Context, id string) (record.Record, error)
		Delete(ctx context.Context, id string) ([]string, error)
		DeleteUnless(ctx context.Context, id string, keep func(context.Context, string) (bool, error)) (bool, error)
		Rename(ctx context.Context, id, title, source string) error
		SetSurface(ctx context.Context, id, surface string) error
		SetPermissionLevel(ctx context.Context, id, level string) error
	}
	Stop      halt.Thread
	Selection interface {
		SetSelection(ctx context.Context, id, model, effort string) error
	}
	Native   native.View
	Table    table.Table[runnerexit.Exit]
	Attached binding.Attached[*spawn.AliasDescriptor]
}
