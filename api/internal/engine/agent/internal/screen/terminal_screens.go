package screen

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type terminalScreens struct {
	descriptor *descriptor.Descriptor
}

func NewTerminalScreens(
	d *descriptor.Descriptor,
) terminal.Screens {
	return terminalScreens{descriptor: d}
}

func (t terminalScreens) MatchTerminalPrompt(
	screen string,
) (
	provider.TerminalPrompt,
	bool,
) {
	return spawn.MatchTerminalPrompt(t.descriptor, screen)
}

func (t terminalScreens) MatchTerminalNotice(
	screen string,
) (
	provider.TerminalNotice,
	bool,
) {
	return spawn.MatchTerminalNotice(t.descriptor, screen)
}
