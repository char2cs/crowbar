package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/revive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	promptanswer "github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/target"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termanswer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termcommand"
)

type promptStages struct {
	prompt           *prompt.Prompt
	answer           promptanswer.Responder
	termwaitAnswer   termanswer.Answerer
	termwaitCommands termcommand.Commands
	revive           *revive.Launcher[modeldelivery.Plan[*mapping.AliasDescriptor]]
}

func newPromptStages(
	ports Ports,
	root *stages,
) promptStages {
	live := root.live
	sending := prompt.New(newPromptDeps(ports, root))
	return promptStages{
		prompt: sending,
		answer: promptanswer.NewResponder(promptanswer.Deps{
			Desk:     root.promptBasics.desk,
			Record:   root.records.Get,
			ByThread: live.Table.ByThread,
			Ledger:   ports.Ledger,
			Agents:   root.agents,
		}),
		termwaitAnswer:   termanswer.NewAnswerer(root.termwait, live.Table.ByThread, ports.Terminal),
		termwaitCommands: termcommand.NewCommands(live.Table.ByThread, root.agents, ports.Ledger),
		revive: revive.NewLauncher(
			live.Table, live.Phases, root.capabilities.Provider.LastActive, reviveCarrier{prompt: sending},
		),
	}
}

func newPromptDeps(
	ports Ports,
	root *stages,
) prompt.Deps {
	live := root.live
	plans := newDescriptorPlans()
	return prompt.Deps{
		Holds:        live.Holds,
		Parks:        live.Parks,
		Ledger:       ports.Ledger,
		Sweep:        ports.LedgerSweep,
		Terminal:     ports.Terminal,
		Records:      root.following,
		Runners:      live.Table,
		Settling:     live.Table,
		Order:        live.Table,
		Launches:     live.Table,
		Agents:       target.NewResolver(root.records, root.lookup),
		Homes:        promptHomes{home: ports.Home},
		PromptPlans:  plans,
		SessionArgs:  plans,
		RestartPlans: plans,
		Paths:        ports.Paths,
		Spawner:      promptSpawner{runner: root.spawnRunner.Runner},
		Displacer:    promptDisplacer{ender: root.runner.Displacing},
		API:          promptAPI{conns: live.Conns},
		Losses:       promptLosses{losses: root.runner.Losses},
		Screens:      root.terminal.Screens,
		Attached:     promptAttached{attached: live.Attached},
		Sigils:       root.promptBasics.sigils,
		Offers:       lookup.NewSelectionCatalog(),
		Handoffs:     root.feeds.Briefing,
		Selections:   root.thread,
		Providers:    root.provider.Choices,
		Phases:       live.Phases,
		Replacements: live.Table,
		Interrupts:   promptInterrupts{interrupter: root.stop.Interrupter},
		Endings:      promptEndings{ender: root.runner.Ending},
		Injections:   root.promptBasics.injections,
	}
}
