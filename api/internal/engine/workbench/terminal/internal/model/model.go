package model

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/emulator"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen"
)

func New(
	cols int,
	rows int,
	scrollbackLines int,
) screen.Screen {
	vm := newVTModel(cols, rows, scrollbackLines, emulator.NewVT)
	return screen.Screen{Input: vm, Geometry: vm, Resources: vm, Titled: vm}
}
