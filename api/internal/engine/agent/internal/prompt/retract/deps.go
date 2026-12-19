package retract

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/control"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Deps struct {
	Holds      *hold.Holds
	Ledger     port.Ledger
	Settling   live.Settling
	API        control.API
	Interrupts control.Interrupts
	Endings    control.Endings
}
