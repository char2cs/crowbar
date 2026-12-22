package boot

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

type progress struct {
	Phase string  `json:"phase"`
	Step  step.ID `json:"step"`
	Index int     `json:"index"`
	Total int     `json:"total"`
}
