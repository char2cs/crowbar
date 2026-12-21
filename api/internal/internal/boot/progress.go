package boot

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/ident"
)

type progress struct {
	Phase string   `json:"phase"`
	Step  ident.ID `json:"step"`
	Index int      `json:"index"`
	Total int      `json:"total"`
}
