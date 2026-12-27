package schedule

import "github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule/internal/timer"

type Timers struct {
	Registrar timer.Registrar
	Opened    timer.Opened
	Runner    timer.Runner
}
