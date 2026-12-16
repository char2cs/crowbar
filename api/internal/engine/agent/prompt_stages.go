package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

type promptStages struct {
	prompt           *prompt.Prompt
	answer           *prompt.AnswerChoice
	termwaitAnswer   *prompt.TermwaitAnswer
	termwaitCommands *prompt.TermwaitCommands
	revive           *lifecycle.ReviveLauncher[prompt.Delivery]
}

func newPromptStages(
	ports Ports,
	root *stages,
) promptStages {
	live := root.live
	sending := prompt.New(newPromptDeps(ports, root))
	return promptStages{
		prompt: sending,
		answer: prompt.NewAnswerChoice(prompt.AnswerDeps{
			Desk:    root.promptBasics.desk,
			Records: root.records,
			Runners: live.table,
			Ledger:  ports.Ledger,
			Agents:  root.agents,
		}),
		termwaitAnswer:   prompt.NewTermwaitAnswer(root.termwait, live.table, ports.Terminal),
		termwaitCommands: prompt.NewTermwaitCommands(live.table, root.agents, ports.Ledger),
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
		Agents:       prompt.NewTargets(root.records, root.lookup),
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
