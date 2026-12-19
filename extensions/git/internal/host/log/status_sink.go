package log

import (
	witlog "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/log"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/check"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/tile"
	"go.bytecodealliance.org/cm"
)

type StatusSink struct {
	imports Imports
}

func NewStatusSink(imports Imports) StatusSink {
	return StatusSink{imports: imports}
}

func (s StatusSink) Status(lines []check.StatusLine) {
	encoded := make([]cm.Tuple[witlog.Tone, string], 0, len(lines))
	for _, line := range lines {
		encoded = append(encoded, cm.Tuple[witlog.Tone, string]{F0: toneOf(line.Tone), F1: line.Text})
	}
	s.imports.Status(cm.ToList(encoded))
}

func toneOf(tone tile.Tone) witlog.Tone {
	switch tone {
	case tile.TonePositive:
		return types.TonePositive
	case tile.ToneWarning:
		return types.ToneWarning
	case tile.ToneNegative:
		return types.ToneNegative
	}
	return types.ToneNeutral
}
