package prompt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/carrier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/entry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/guard"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/inquiry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/lead"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/queue"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/reference"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/relay"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/retractor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/reviver"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/sender"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/settler"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/staged"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/switcher"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed"
)

type Prompt struct {
	sender    sender.Sender
	switcher  switcher.Switcher
	selector  staged.Selector
	retractor retractor.Retractor
	settler   settler.Settler
	reviver   reviver.Reviver
	queue     queue.Queue
	flights   *inquiry.Flights
	inquirer  inquiry.Inquirer
}

func New(
	deps Deps,
) *Prompt {
	settling := settler.New(settler.Deps{
		Ledger:    deps.Ledger,
		Sweep:     deps.Sweep,
		ByThread:  deps.Runners.ByThread,
		Launching: deps.Launches.Launching,
	})
	pending := guard.New(guard.Deps{
		Ledger:   deps.Ledger,
		ByThread: deps.Runners.ByThread,
		ByRunner: deps.Runners.ByRunner,
		Orphaned: settling.Orphaned,
		AtWork:   deps.Screens.AtWork,
		Commands: deps.Commands.Settle,
		Target:   deps.Agents.Resolve,
		Prior:    entry.Prior,
	})
	recorder := entry.NewRecorder(deps.Ledger)
	restarter := launch.New(deps.Records, deps.RestartPlans.RestartRequired)
	dispatcher := reference.NewDispatcher(deps.Homes.Home, deps.Paths.AttachmentsDir)
	resolver := delivery.NewResolver(delivery.Deps{
		Plan:        launch.NewPlanner(deps.Ledger, deps.SessionArgs.SessionAssignArg, deps.RestartPlans.SessionPinsRelay).Plan,
		Require:     restarter.Require,
		FreshSteps:  deps.PromptPlans.FreshPromptSteps,
		ResumeSteps: deps.PromptPlans.ResumePromptSteps,
		ResumeArg:   deps.SessionArgs.ResumeArg,
		Handoff:     delivery.NewHandoff(deps.Ledger, deps.Handoffs),
	})
	displacer := carrier.NewDisplacer(carrier.DisplacerDeps{
		Ledger:        deps.Ledger,
		ByThread:      deps.Runners.ByThread,
		InTurnOrder:   deps.Order.InTurnOrder,
		MarkDisplaced: deps.Displacer.MarkDisplaced,
		QuitOutgoing:  deps.Displacer.QuitOutgoing,
		RequireIdle:   pending.RequireIdle,
		Resolve:       resolver.Resolve,
	})
	carrying := carrier.NewCarrier(carrier.Deps{
		BeginLaunch: deps.Launches.BeginLaunch,
		ByRunner:    deps.Runners.ByRunner,
		Connected:   deps.API.Connected,
		Spawn:       deps.Spawner.Spawn,
		Record:      recorder.Record,
		Fail:        settling.Fail,
		Displace:    displacer.Displace,
	})
	typing := newTypist(deps, pending, restarter, dispatcher, recorder, settling, carrying)
	relaying := relay.NewSender(relay.Deps{
		Ledger:          deps.Ledger,
		Connected:       deps.API.Connected,
		Push:            deps.API.Push,
		LoseAPISession:  deps.Losses.LoseAPISession,
		RecordInjection: deps.Injections.RecordInjection,
		Selection:       restarter.Selection,
		Dispatch:        dispatcher.Dispatch,
		Record:          recorder.Record,
		Fail:            settling.Fail,
		Commit:          carrying.Commit,
	})
	leading := lead.New(lead.Deps{
		Record:     deps.Records.Get,
		Logs:       deps.Logs,
		MCPEnabled: deps.Providers.MCPEnabled,
		Keep:       deps.Files.Keep,
	})
	sending := sender.New(sender.Deps{
		Holds:            deps.Holds,
		Record:           deps.Records.Get,
		View:             deps.Settling.View,
		AwaitDormant:     deps.Settling.AwaitDormant,
		ByThread:         deps.Runners.ByThread,
		Target:           deps.Agents.Resolve,
		RequireFolder:    deps.RequireFolder,
		Replay:           pending.Replay,
		RequireIdle:      pending.RequireIdle,
		RequireNoPending: pending.RequireNoPending,

		Lead:      leading.Lead,
		SendTyped: typing.Send,
		SendRelay: relaying.Send,
		Resolve:   resolver.Resolve,
		Launch:    carrying.Launch,
	})
	selector := newSelector(deps, pending)
	reviving := newReviver(deps, pending, resolver, carrying, leading)
	switching := newSwitcher(deps, selector, sending, reviving)
	flights := inquiry.NewFlights()
	return &Prompt{
		sender:    sending,
		switcher:  switching,
		selector:  selector,
		retractor: newRetractor(deps),
		settler:   settling,
		reviver:   reviving,
		queue:     newQueue(deps, pending, switching),
		flights:   flights,
		inquirer:  inquiry.New(flights, deps.Ledger),
	}
}

func newQueue(
	deps Deps,
	pending guard.Guard,
	switching switcher.Switcher,
) queue.Queue {
	return queue.New(queue.Deps{
		Ledger:           deps.Ledger,
		Sweep:            deps.Sweep,
		Record:           deps.Records.Get,
		AtTerminal:       deps.AtTerminal,
		RequireAccepting: pending.RequireAccepting,
		Normalise:        sender.Normalise,
		Deliver:          switching.Send,
	})
}

func newTypist(
	deps Deps,
	pending guard.Guard,
	restarter launch.Restarter,
	dispatcher reference.Dispatcher,
	recorder entry.Recorder,
	settling settler.Settler,
	carrying carrier.Carrier,
) typed.Sender {
	return typed.NewSender(typed.Deps{
		Terminal:        deps.Terminal,
		Parks:           deps.Parks,
		Unending:        deps.Runners.Unending,
		InTurnOrder:     deps.Order.InTurnOrder,
		Connected:       deps.API.Connected,
		Attached:        deps.Attached.Attached,
		Await:           deps.Screens.Await,
		Dialog:          deps.Dialogs.DialogShowing,
		Ledger:          deps.Ledger,
		GuardSigils:     deps.Sigils.Guard,
		RecordInjection: deps.Injections.RecordInjection,
		Selection:       restarter.Selection,
		Dispatch:        dispatcher.Dispatch,
		Record:          recorder.Record,
		Fail:            settling.Fail,
		Commit:          carrying.Commit,

		TakesWhileWorking: pending.TakesWhileWorking,
	})
}

func newSelector(
	deps Deps,
	pending guard.Guard,
) staged.Selector {
	return staged.New(staged.Deps{
		Holds:            deps.Holds,
		Ledger:           deps.Ledger,
		Record:           deps.Records.Get,
		SetSelection:     deps.Selections.SetSelection,
		Target:           deps.Agents.Resolve,
		Models:           deps.Offers.Models,
		Efforts:          deps.Offers.Efforts,
		RequireAccepting: pending.RequireAccepting,
	})
}

func newReviver(
	deps Deps,
	pending guard.Guard,
	resolver delivery.Resolver,
	carrying carrier.Carrier,
	leading lead.Lead,
) reviver.Reviver {
	return reviver.New(reviver.Deps{
		RequireEnabled: deps.Providers.RequireEnabled,
		RequireNotBusy: pending.RequireNotBusy,
		Target:         deps.Agents.Resolve,
		ByThread:       deps.Runners.ByThread,
		Resolve:        resolver.Resolve,
		Launch:         carrying.Launch,
		Lead:           leading.Lead,
	})
}

func newRetractor(
	deps Deps,
) retractor.Retractor {
	return retractor.New(retractor.Deps{
		Record:     deps.Records.Get,
		Holds:      deps.Holds,
		Ledger:     deps.Ledger,
		View:       deps.Settling.View,
		Connected:  deps.API.Connected,
		Interrupt:  deps.Interrupts.Interrupt,
		MarkEnding: deps.Endings.MarkEnding,
		EndMarked:  deps.Endings.EndMarked,
	})
}

func newSwitcher(
	deps Deps,
	selector staged.Selector,
	sending sender.Sender,
	reviving reviver.Reviver,
) switcher.Switcher {
	return switcher.New(switcher.Deps{
		Holds:            deps.Holds,
		ByThread:         deps.Runners.ByThread,
		Enter:            deps.Phases.Enter,
		ReplacementPhase: deps.Replacements.ReplacementPhase,
		Validate:         selector.Validate,
		Commit:           selector.Commit,
		Held:             sending.Held,
		Plan:             reviving.Plan,
		Launch:           reviving.Launch,
	})
}
