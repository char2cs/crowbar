package lifecycle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/render"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/environment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type Deps struct {
	Config        environment.Config
	BinPath       env.BinPath
	Ledger        ledger.Ledger
	Paths         env.Paths
	Terminal      terminal.Host
	HookURL       hook.URL
	PromptTexts   prompt.Texts
	Agents        port.HookAgents
	Conns         registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
	Live          table.Table[runnerexit.Exit]
	Surfaces      presence.Surfaces
	Holds         lease.Holds
	Phases        progress.Phases
	Touch         progress.Snapshots
	Records       supplier.Records
	Following     supplier.Records
	Providers     supplier.Providers
	Descriptors   supplier.Descriptors
	Contexts      supplier.ThreadContexts
	Injections    supplier.Injections
	Plan          step.SelectionPlan
	Tokens        render.Tokens
	Dirs          runnerdep.Dirs
	Losses        runnerdep.Losses
	Exits         runnerdep.Exits
	Retirer       runnerdep.TurnRetirer
	Origin        func(threadID, providerID, relayID string) protocol.ApidriverOrigin
	Hook          func(ctx context.Context, runnerID, providerID, event string, raw []byte) (reply []byte, ask string, err error)
	Await         func(ctx context.Context, askID string) (stdout []byte, err error)
	Guard         func(chars []string, escape, threadID, text string) string
	Materialize   func(home, threadID, text string) string
	Inject        func(ctx context.Context, req mcpinject.Request) (mcpinject.Injection, error)
	ClaimEnd      func(runnerID string) (claim table.Claim[runnerexit.Exit], ok bool)
	Wake          func()
	CommitCarried func(ctx context.Context, threadID, model, effort string) error
}
