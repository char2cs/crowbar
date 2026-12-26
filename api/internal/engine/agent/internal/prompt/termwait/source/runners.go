package source

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type Runners interface {
	Started() []model.Runner
}
