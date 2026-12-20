package table

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type Claim[X any] struct {
	Runner  model.Runner
	Started bool
	Cause   string
	Exit    X
}
