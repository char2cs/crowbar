package attachment

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type AttachDeps struct {
	Conns             registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
	Attached          binding.Attached[*spawn.AliasDescriptor]
	Surfaces          presence.Surfaces
	Running           presence.Running
	Terminal          terminal.Host
	Bin               env.BinPath
	Ledger            ledger.Ledger
	GetRecord         func(ctx context.Context, id string) (record.Record, error)
	AttachArgv        func(d *spawn.AliasDescriptor, tctx template.Values) []string
	HandOver          func(runnerID string)
	ExitUnlessAnother func(ctx context.Context, runnerID string)
	Touch             progress.Snapshots
}
