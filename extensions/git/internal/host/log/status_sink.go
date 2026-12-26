package log

import (
	"go.bytecodealliance.org/cm"

	witlog "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/log"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/toolcheck"
)

type statusSink struct {
	imports Imports
}

func NewStatusSink(imports Imports) toolcheck.StatusSink {
	return statusSink{imports: imports}
}

func (s statusSink) Status(lines []toolcheck.StatusLine) {
	encoded := make([]cm.Tuple[witlog.Tone, string], 0, len(lines))
	for _, line := range lines {
		encoded = append(encoded, cm.Tuple[witlog.Tone, string]{F0: toneOf(line.Tone), F1: line.Text})
	}
	s.imports.Status(cm.ToList(encoded))
}

func toneOf(tone view.Tone) witlog.Tone {
	switch tone {
	case view.TonePositive:
		return types.TonePositive
	case view.ToneWarning:
		return types.ToneWarning
	case view.ToneNegative:
		return types.ToneNegative
	case view.ToneNeutral, view.ToneMuted, view.ToneAccent:
	}
	return types.ToneNeutral
}
