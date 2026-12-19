package prompt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type TermwaitRunners interface {
	Started() []model.Runner
}
