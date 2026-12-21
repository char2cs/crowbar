package diff

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/emulator"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/shadow"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/trait"
)

type view struct {
	emu             emulator.Emulator
	shadow          *shadow.State
	scrollbackLines int
}

func viewOf(
	m screen.Screen,
) (
	v view,
	ok bool,
) {
	observed, ok := m.Input.(trait.Observed)
	if !ok {
		return view{}, false
	}
	_, _, _, scrollbackLines := m.HeaderState()
	return view{emu: observed.Emulator(), shadow: observed.Shadow(), scrollbackLines: scrollbackLines}, true
}
