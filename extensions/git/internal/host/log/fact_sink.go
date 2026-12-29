package log

import (
	"go.bytecodealliance.org/cm"

	witlog "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/log"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/toolcheck"
)

type factSink struct {
	imports Imports
}

func NewFactSink(imports Imports) toolcheck.FactSink {
	return factSink{imports: imports}
}

func (s factSink) Facts(
	title string,
	facts []toolcheck.Fact,
) {
	encoded := make([]witlog.Fact, 0, len(facts))
	for _, fact := range facts {
		note := cm.None[string]()
		if fact.Note != "" {
			note = cm.Some(fact.Note)
		}
		encoded = append(encoded, witlog.Fact{Label: fact.Label, Value: fact.Value, Tone: toneOf(fact.Tone), Note: note})
	}
	s.imports.Facts(title, cm.ToList(encoded))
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
