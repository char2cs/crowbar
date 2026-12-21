package step

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/ident"
)

type Progress struct {
	Phase Phase
	Step  ident.ID
	Index int
	Total int
}
