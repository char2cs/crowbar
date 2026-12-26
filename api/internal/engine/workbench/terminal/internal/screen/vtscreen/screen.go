package vtscreen

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/emulator"
)

func New(
	cols int,
	rows int,
	scrollbackLines int,
) screen.Screen {
	return screenOf(newVTModel(cols, rows, scrollbackLines, emulator.NewVT))
}

func screenOf(
	vm *vtModel,
) screen.Screen {
	return screen.Screen{Input: vm, Geometry: vm, Resources: vm, Titled: vm}
}
