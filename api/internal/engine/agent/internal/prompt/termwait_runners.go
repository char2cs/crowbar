package prompt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type TermwaitRunners interface {
	Started() []session.Runner
}
