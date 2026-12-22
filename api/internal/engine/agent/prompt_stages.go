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
			ByThread: live.table.ByThread,
			Ledger:   ports.Ledger,
			Agents:   root.agents,
		}),
		termwaitAnswer:   termanswer.NewAnswerer(root.termwait, live.table.ByThread, ports.Terminal),
		termwaitCommands: termcommand.NewCommands(live.table.ByThread, root.agents, ports.Ledger),
		revive: revive.NewLauncher(
			live.table, live.phases, root.capabilities.provider.LastActive, reviveCarrier{prompt: sending},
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
		Holds:        live.holds,
		Parks:        live.parks,
		Ledger:       ports.Ledger,
		Sweep:        ports.LedgerSweep,
		Terminal:     ports.Terminal,
		Records:      root.following,
		Runners:      live.table,
		Settling:     live.table,
		Order:        live.table,
		Launches:     live.table,
		Agents:       target.NewResolver(root.records, root.lookup),
		Homes:        promptHomes{home: ports.Home},
		PromptPlans:  plans,
		SessionArgs:  plans,
		RestartPlans: plans,
		Paths:        ports.Paths,
		Spawner:      promptSpawner{runner: root.spawnRunner.Runner},
		Displacer:    promptDisplacer{ender: root.runner.displacing},
		API:          promptAPI{conns: live.conns},
		Losses:       promptLosses{losses: root.runner.losses},
		Screens:      root.terminal.screens,
		Attached:     promptAttached{attached: live.attached},
		Sigils:       root.promptBasics.sigils,
		Offers:       lookup.NewSelectionCatalog(),
		Handoffs:     root.feeds.Briefing,
		Selections:   root.thread,
		Providers:    root.provider.Choices,
		Phases:       live.phases,
		Replacements: live.table,
		Interrupts:   promptInterrupts{interrupter: root.stop.interrupter},
		Endings:      promptEndings{ender: root.runner.ending},
		Injections:   root.promptBasics.injections,
	}
}
