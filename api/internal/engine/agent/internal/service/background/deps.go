package background

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/background/internal/reading"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/background/internal/starting"
)

type Deps struct {
	Starting starting.Deps
	Reading  reading.Deps
}
