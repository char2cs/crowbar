package prompt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/control"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/surface"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Deps struct {
	Holds        *hold.Holds
	Parks        *hold.Parks
	Ledger       port.Ledger
	Sweep        port.LedgerSweep
	Terminal     port.Terminal
	Records      store.Records
	Runners      live.Runners
	Settling     live.Settling
	Order        live.Order
	Launches     live.Launches
	Agents       capability.Agents
	Homes        store.Homes
	PromptPlans  capability.Plans
	SessionArgs  capability.SessionArgs
	RestartPlans capability.RestartPlans
	Paths        store.Paths
	Spawner      control.Spawner
	Displacer    control.Displacer
	API          control.API
	Losses       control.Losses
	Screens      surface.Screens
	Attached     surface.Attached
	Sigils       surface.Sigils
	Offers       capability.Offers
	Handoffs     store.Handoffs
	Selections   store.Selections
	Providers    capability.Providers
	Phases       live.Phases
	Replacements live.Replacements
	Interrupts   control.Interrupts
	Endings      control.Endings
	Injections   surface.Injected
}
