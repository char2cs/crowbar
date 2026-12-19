package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/target"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait"
)

type promptStages struct {
	prompt           *prompt.Prompt
	answer           *choice.Answerer
	termwaitAnswer   *termwait.Answerer
	termwaitCommands *termwait.Commands
	revive           *lifecycle.ReviveLauncher[delivery.Plan]
}

func newPromptStages(
	ports Ports,
	root *stages,
) promptStages {
	live := root.live
	sending := prompt.New(newPromptDeps(ports, root))
	return promptStages{
		prompt: sending,
		answer: choice.NewAnswerer(choice.Deps{
			Desk:    root.promptBasics.desk,
			Records: root.records,
			Runners: live.table,
			Ledger:  ports.Ledger,
			Agents:  root.agents,
		}),
		termwaitAnswer:   termwait.NewAnswerer(root.termwait, live.table, ports.Terminal),
		termwaitCommands: termwait.NewCommands(live.table, root.agents, ports.Ledger),
		revive: lifecycle.NewReviveLauncher(
			live.table, live.phases, root.capabilities.provider, reviveCarrier{prompt: sending},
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
		Spawner:      promptSpawner{runner: root.spawnRunner.runner},
		Displacer:    promptDisplacer{ender: root.runner.ender},
		API:          promptAPI{conns: live.conns},
		Losses:       promptLosses{losses: root.runner.losses},
		Screens:      root.terminal.screens,
		Attached:     promptAttached{attached: live.attached},
		Sigils:       root.promptBasics.sigils,
		Offers:       newSelectionCatalog(),
		Handoffs:     root.feeds.conversations,
		Selections:   root.thread,
		Providers:    root.provider.choices,
		Phases:       live.phases,
		Replacements: live.table,
		Interrupts:   promptInterrupts{interrupter: root.stop.interrupter},
		Endings:      promptEndings{ender: root.runner.ender},
		Injections:   root.promptBasics.injections,
	}
}
