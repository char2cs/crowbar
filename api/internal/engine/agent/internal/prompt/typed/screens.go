package typed

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed/internal/composer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Screens = composer.Reader

func NewScreens(
	terminal port.TerminalScreen,
) *Screens {
	return composer.NewReader(terminal)
}
