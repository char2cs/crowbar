package prompt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Deps struct {
	Holds        *thread.LiveHolds
	Parks        *thread.LiveParks
	Ledger       port.Ledger
	Sweep        port.LedgerSweep
	Terminal     port.Terminal
	Records      Records
	Runners      Runners
	Settling     Settling
	Order        TurnOrder
	Launches     Launches
	Agents       Agents
	Homes        Homes
	PromptPlans  PromptPlans
	SessionArgs  SessionArgs
	RestartPlans RestartPlans
	Paths        Paths
	Spawner      Spawner
	Displacer    Displacer
	API          API
	Losses       Losses
	Screens      Screens
	Attached     Attached
	Sigils       Sigils
	Offers       Offers
	Handoffs     Handoffs
	Selections   Selections
	Providers    Providers
	Phases       Phases
	Replacements Replacements
	Interrupts   Interrupts
	Endings      Endings
	Injections   Injected
}
