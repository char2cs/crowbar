package source

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type Runners interface {
	Started() []session.Runner
}
