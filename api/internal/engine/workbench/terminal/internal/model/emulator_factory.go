package model

import "github.com/charmbracelet/x/vt"

type emulatorFactory func(
	cols int,
	rows int,
	callbacks vt.Callbacks,
	scrollbackLines int,
) emulator
