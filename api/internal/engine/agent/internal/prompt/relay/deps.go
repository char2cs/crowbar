package relay

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/carry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/control"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/entry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/restart"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/settle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/surface"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Deps struct {
	Ledger     port.Ledger
	API        control.API
	Losses     control.Losses
	Injections surface.Injected
	Restarter  *restart.Restarter
	Dispatcher *attachment.Dispatcher
	Recorder   *entry.Recorder
	Settler    *settle.Settler
	Carrier    *carry.Carrier
}
