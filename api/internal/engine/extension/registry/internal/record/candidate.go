package record

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Candidate struct {
	ID      extension.ID
	Release Release
	Compat  Compat
	Storage int
}
