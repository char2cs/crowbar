package dispatch

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/render/site"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/revive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	modelterminal "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	promptanswer "github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer"
	promptdelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/injection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/target"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termanswer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termcommand"
	termwait "github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type PromptStages struct {
	Prompt         *prompt.Prompt
	Answer         promptanswer.Responder
	TermwaitAnswer termanswer.Answerer
	Revive         *revive.Launcher[modeldelivery.Plan[*mapping.AliasDescriptor]]
}

func NewPromptStages(
	records *store.Store,
	following supplier.Records,
	holds lease.Holds,
	parks exclusion.Parks,
	history ledgerport.Ledger,
	sweep ledgerport.Sweep,
	terminal terminalport.Host,
	live table.Table[runnerexit.Exit],
	phases progress.Phases,
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
	attached binding.Attached[*spawn.AliasDescriptor],
	descriptors supplier.Descriptors,
	agents port.HookAgents,
	paths env.Paths,
	ending process.Ending,
	displacing process.Displacing,
	screens interface {
		Await(ctx context.Context, sessionID string, ready func(modelterminal.ScreenState) bool) error
		AtWork(d *mapping.AliasDescriptor, sessionID string) bool
	},
	desk *promptanswer.Desk,
	sigils typed.Marks,
	injections injection.Registry,
	handoffs promptdelivery.Handoffs,
	selections interface {
		SetSelection(ctx context.Context, id, model, effort string) error
	},
	providers supplier.Providers,
	logs chatlog.Read,
	files interface {
		Keep(threadID, name string, data []byte) (path string, err error)
	},
	waiting termwait.Watcher,
	lastActive func(ctx context.Context, threadID string) (string, error),
	homes interface {
		Home() (string, error)
	},
	spawner interface {
		Spawn(ctx context.Context, threadID, providerID string, in modeldelivery.SpawnInput) (runnerID string, err error)
	},
	losses interface {
		LoseAPISession(ctx context.Context, threadID string, live model.Runner, sessionID string, cause error)
	},
	interrupts interface {
		Interrupt(ctx context.Context, runner model.Runner) bool
	},
	carrier func(sending *prompt.Prompt) revive.Carrier[modeldelivery.Plan[*mapping.AliasDescriptor]],
) PromptStages {
	plans := newDescriptorPlans()
	sending := prompt.New(prompt.Deps{
		Holds:         holds,
		Parks:         parks,
		Ledger:        history,
		Sweep:         sweep,
		Terminal:      terminal,
		Records:       following,
		RequireFolder: site.RequireFolder,
		Runners:       live,
		Settling:      live,
		Order:         live,
		Launches:      live,
		Agents:        target.NewResolver(records, descriptors),
		Homes:         homes,
		PromptPlans:   plans,
		SessionArgs:   plans,
		RestartPlans:  plans,
		Paths:         paths,
		Spawner:       spawner,
		Displacer:     promptDisplacer{ender: displacing},
		API:           promptAPI{conns: conns},
		Losses:        losses,
		Screens:       screens,
		AtTerminal:    func(threadID string) bool { return waiting.Wait(threadID).Waiting },
		Dialogs:       plans,
		Commands:      termcommand.NewCommands(live.ByThread, agents, history),
		Attached:      promptAttached{attached: attached},
		Sigils:        sigils,
		Offers:        lookup.NewSelectionCatalog(),
		Handoffs:      handoffs,
		Selections:    selections,
		Providers:     providers,
		Logs:          logs,
		Files:         files,
		Phases:        phases,
		Replacements:  live,
		Interrupts:    interrupts,
		Endings:       promptEndings{ender: ending},
		Injections:    injections,
	})
	return PromptStages{
		Prompt: sending,
		Answer: promptanswer.NewResponder(promptanswer.Deps{
			Desk: desk, Record: records.Get, ByThread: live.ByThread, Ledger: history, Agents: agents,
		}),
		TermwaitAnswer: termanswer.NewAnswerer(waiting, live.ByThread, terminal),
		Revive:         revive.NewLauncher(live, phases, lastActive, carrier(sending)),
	}
}
