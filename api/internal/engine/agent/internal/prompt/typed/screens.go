package typed

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed/internal/composer"
	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type Screens = composer.Reader

func NewScreens(
	terminal terminalport.ScreenReader,
) Screens {
	return composer.NewReader(terminal)
}
