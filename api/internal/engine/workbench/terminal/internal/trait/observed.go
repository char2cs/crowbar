package trait

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/emulator"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/shadow"
)

type Observed interface {
	Emulator() emulator.Emulator
	Shadow() *shadow.State
	ReconcileAltScreen()
}
