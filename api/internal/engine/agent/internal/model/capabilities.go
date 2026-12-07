package model

import "slices"

type Capabilities struct {
	PromptSubmit bool

	Delivery string

	PromptAcceptsDuring []string

	SlashCatalog bool

	Telemetry bool

	ModelSelect  bool
	EffortSelect bool

	ModelDiscovery bool

	TerminalPrompts bool

	Compaction bool

	ShellStop bool

	Hotswap bool

	HasTerminal bool

	TerminalStartHere bool

	Observes []string
}

func (c Capabilities) Declares(kind string) bool {
	return slices.Contains(c.Observes, kind)
}
