package choicemap

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/payload"
)

const (
	suggestionLabelPrefix  = "suggestion_label."
	suggestionLabelDefault = suggestionLabelPrefix + "default"
)

func SuggestionOptions(
	source payload.Payload[descriptor.Expr],
	suggestions []any,
) (out []choice.Option) {
	fields := source.Fields
	out = make([]choice.Option, 0, len(suggestions))
	for i, suggestion := range suggestions {
		if len(out) >= maxChoiceOptions {
			break
		}
		object, _ := suggestion.(map[string]any)
		description := source.Over(object).String(fields["suggestion_description"])
		label, exact := suggestionLabel(source, suggestion, description)
		if label == "" {
			continue
		}
		if exact {
			description = ""
		}
		out = append(out, choice.Option{
			ID:          choice.SuggestionOptionID(i),
			Kind:        choice.OptionSuggestion,
			Label:       label,
			Description: description,
		})
	}
	return out
}

func suggestionLabel(
	source payload.Payload[descriptor.Expr],
	suggestion any,
	description string,
) (
	label string,
	exact bool,
) {
	fields := source.Fields
	kind := suggestionKind(source, suggestion)
	if kind == "" {
		return fields[suggestionLabelDefault].Literal(), false
	}
	label = fields[suggestionLabelPrefix+kind+"."+description].Literal()
	if description != "" && label != "" {
		return label, true
	}
	label = fields[suggestionLabelPrefix+kind].Literal()
	if label != "" {
		return label, false
	}
	return fields[suggestionLabelDefault].Literal(), false
}

func suggestionKind(
	source payload.Payload[descriptor.Expr],
	suggestion any,
) string {
	typed := source.Fields["suggestion_type"]
	if len(typed) == 0 {
		return descriptor.OfferName(suggestion)
	}
	object, _ := suggestion.(map[string]any)
	return source.Over(object).String(typed)
}
