package prompt

import (
	"context"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/carry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/entry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/guard"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/relay"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/restart"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/retract"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/revive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/send"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/settle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/staged"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/swap"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type Prompt struct {
	sender    *send.Sender
	swapper   *swap.Swapper
	selector  *staged.Selector
	retractor *retract.Retractor
	settler   *settle.Settler
	reviver   *revive.Reviver
}

func New(
	deps Deps,
) *Prompt {
	settler := settle.New(settle.Deps{
		Ledger:   deps.Ledger,
		Sweep:    deps.Sweep,
		Runners:  deps.Runners,
		Launches: deps.Launches,
	})
	pending := guard.New(guard.Deps{Ledger: deps.Ledger, Runners: deps.Runners, Settler: settler})
	recorder := entry.NewRecorder(deps.Ledger)
	restarter := restart.New(deps.Records, deps.RestartPlans)
	dispatcher := attachment.NewDispatcher(deps.Homes, deps.Paths)
	resolver := delivery.NewResolver(delivery.Deps{
		Launches:  launch.NewPlanner(deps.Ledger, deps.SessionArgs, deps.RestartPlans),
		Restarter: restarter,
		Handoff:   delivery.NewHandoff(deps.Ledger, deps.Handoffs),
		Plans:     deps.PromptPlans,
		Args:      deps.SessionArgs,
	})
	displacer := carry.NewDisplacer(carry.DisplacerDeps{
		Ledger:   deps.Ledger,
		Runners:  deps.Runners,
		Order:    deps.Order,
		Quit:     deps.Displacer,
		Guard:    pending,
		Resolver: resolver,
	})
	carrier := carry.NewCarrier(carry.Deps{
		Launches:  deps.Launches,
		Runners:   deps.Runners,
		API:       deps.API,
		Spawner:   deps.Spawner,
		Recorder:  recorder,
		Settler:   settler,
		Displacer: displacer,
	})
	sender := send.New(send.Deps{
		Holds:    deps.Holds,
		Records:  deps.Records,
		Settling: deps.Settling,
		Runners:  deps.Runners,
		Agents:   deps.Agents,
		Guard:    pending,
		Typed: typed.NewSender(typed.Deps{
			Terminal:   deps.Terminal,
			Parks:      deps.Parks,
			Runners:    deps.Runners,
			Order:      deps.Order,
			API:        deps.API,
			Attached:   deps.Attached,
			Screens:    deps.Screens,
			Sigils:     deps.Sigils,
			Injections: deps.Injections,
			Restarter:  restarter,
			Dispatcher: dispatcher,
			Recorder:   recorder,
			Settler:    settler,
			Carrier:    carrier,
		}),
		Relay: relay.NewSender(relay.Deps{
			Ledger:     deps.Ledger,
			API:        deps.API,
			Losses:     deps.Losses,
			Injections: deps.Injections,
			Restarter:  restarter,
			Dispatcher: dispatcher,
			Recorder:   recorder,
			Settler:    settler,
			Carrier:    carrier,
		}),
		Resolver: resolver,
		Carrier:  carrier,
	})
	selector := staged.New(staged.Deps{
		Holds:      deps.Holds,
		Ledger:     deps.Ledger,
		Records:    deps.Records,
		Selections: deps.Selections,
		Agents:     deps.Agents,
		Offers:     deps.Offers,
		Guard:      pending,
	})
	reviver := revive.New(revive.Deps{
		Providers: deps.Providers,
		Agents:    deps.Agents,
		Runners:   deps.Runners,
		Guard:     pending,
		Resolver:  resolver,
		Carrier:   carrier,
	})
	return &Prompt{
		sender: sender,
		swapper: swap.New(swap.Deps{
			Holds:        deps.Holds,
			Runners:      deps.Runners,
			Phases:       deps.Phases,
			Replacements: deps.Replacements,
			Sender:       sender,
			Selector:     selector,
			Reviver:      reviver,
		}),
		selector: selector,
		retractor: retract.New(retract.Deps{
			Holds:      deps.Holds,
			Ledger:     deps.Ledger,
			Settling:   deps.Settling,
			API:        deps.API,
			Interrupts: deps.Interrupts,
			Endings:    deps.Endings,
		}),
		settler: settler,
		reviver: reviver,
	}
}

func (p *Prompt) Send(
	ctx context.Context,
	threadID string,
	text string,
	clientRequestID string,
) (
	submission.Submission,
	error,
) {
	return p.sender.Send(ctx, threadID, text, clientRequestID)
}

func (p *Prompt) SendWithSwitch(
	ctx context.Context,
	threadID string,
	text string,
	clientRequestID string,
	provider string,
	selection *modelselection.Chat,
) (
	submission.Submission,
	error,
) {
	return p.swapper.Send(ctx, threadID, text, clientRequestID, provider, selection)
}

func (p *Prompt) SetSelection(
	ctx context.Context,
	threadID string,
	modelID string,
	effort string,
) error {
	return p.selector.Set(ctx, threadID, modelID, effort)
}

func (p *Prompt) Retract(
	ctx context.Context,
	threadID string,
	requestID string,
) (
	retract.Result,
	error,
) {
	return p.retractor.Retract(ctx, threadID, requestID)
}

func (p *Prompt) SettleOnBoot(
	ctx context.Context,
) error {
	return p.settler.OnBoot(ctx)
}

func (p *Prompt) PlanDelivery(
	ctx context.Context,
	threadID string,
	providerID string,
) (
	delivery.Plan,
	error,
) {
	return p.reviver.Plan(ctx, threadID, providerID)
}

func (p *Prompt) LaunchDelivery(
	ctx context.Context,
	held *hold.Hold,
	record threadrecord.Record,
	requestID string,
	text string,
	selection *modelselection.Chat,
	planned delivery.Plan,
) (
	submission.Submission,
	error,
) {
	return p.reviver.Launch(ctx, held, record, requestID, text, selection, planned)
}
