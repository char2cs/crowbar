package diff

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/capability"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/decmode"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/emulator"
)

type view struct {
	emu             emulator.Emulator
	shadow          *decmode.State
	scrollbackLines int
}

func viewOf(
	m screen.Screen,
) (
	v view,
	ok bool,
) {
	observed, ok := m.Input.(capability.Observed)
	if !ok {
		return view{}, false
	}
	_, _, _, scrollbackLines := m.HeaderState()
	return view{emu: observed.Emulator(), shadow: observed.Shadow(), scrollbackLines: scrollbackLines}, true
}
