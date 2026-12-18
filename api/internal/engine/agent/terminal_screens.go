package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type terminalScreens struct {
	descriptor *descriptor.Descriptor
}

func (t terminalScreens) MatchTerminalPrompt(
	screen string,
) (
	terminal.Prompt,
	bool,
) {
	return spawn.MatchTerminalPrompt(t.descriptor, screen)
}

func (t terminalScreens) MatchTerminalNotice(
	screen string,
) (
	terminal.Notice,
	bool,
) {
	return spawn.MatchTerminalNotice(t.descriptor, screen)
}
