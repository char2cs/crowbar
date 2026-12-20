package typed

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed/internal/sigil"
)

type Marks = sigil.Marks

func NewMarks() *Marks {
	return sigil.NewMarks()
}
