package capability

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/decmode"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/emulator"
)

type Observed interface {
	Emulator() emulator.Emulator
	Shadow() *decmode.State
	ReconcileAltScreen()
}
