package relocate

import (
	"context"

	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/compaction"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/shell"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/capcall"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

type CompactStages struct {
	Compact   compaction.Compaction
	Shellstop shell.Stopper
}

func NewCompactStages(
	capabilities func(
		ctx context.Context,
		threadID string,
	) (
		view capcall.CapabilitiesView,
		err error,
	),
	history ledgerport.Ledger,
	live table.Table[runnerexit.Exit],
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
	submit func(
		ctx context.Context,
		threadID string,
		text string,
		requestID string,
	) error,
) CompactStages {
	text := shell.NewText(capabilities, relay.OutboundCall, live)
	return CompactStages{
		Compact:   compaction.New(capabilities, relay.OutboundCall, submit, live, conns),
		Shellstop: shell.NewStopper(history, text, submit),
	}
}
