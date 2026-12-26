package emulator

import "github.com/charmbracelet/x/vt"

type Factory func(
	cols int,
	rows int,
	callbacks vt.Callbacks,
	scrollbackLines int,
) Emulator
