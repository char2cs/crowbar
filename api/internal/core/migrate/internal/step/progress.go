package step

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ident"
)

type Progress struct {
	Phase Phase
	Step  ident.ID
	Index int
	Total int
}
