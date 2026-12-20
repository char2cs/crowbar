package schedule

import "github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule/internal/role"

type Timers struct {
	Registrar role.Registrar
	Spaces    role.Spaces
	Runner    role.Runner
}
