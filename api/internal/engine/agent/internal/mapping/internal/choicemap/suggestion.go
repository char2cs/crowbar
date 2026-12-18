package choicemap

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapfield"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

const (
	suggestionLabelPrefix  = "suggestion_label."
	suggestionLabelDefault = suggestionLabelPrefix + "default"
)

func SuggestionOptions(
	fields descriptor.FieldMap,
	suggestions []any,
) (out []model.ChoiceOption) {
	out = make([]model.ChoiceOption, 0, len(suggestions))
	for i, suggestion := range suggestions {
		if len(out) >= maxChoiceOptions {
			break
		}
		object, _ := suggestion.(map[string]any)
		description := mapfield.String(object, fields["suggestion_description"])
		label, exact := suggestionLabel(fields, suggestion, description)
		if label == "" {
			continue
		}
		if exact {
			description = ""
		}
		out = append(out, model.ChoiceOption{
			ID:          model.SuggestionOptionID(i),
			Kind:        model.ChoiceOptionSuggestion,
			Label:       label,
			Description: description,
		})
	}
	return out
}

func suggestionLabel(
	fields descriptor.FieldMap,
	suggestion any,
	description string,
) (
	label string,
	exact bool,
) {
	kind := suggestionKind(fields, suggestion)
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
	fields descriptor.FieldMap,
	suggestion any,
) string {
	typed := fields["suggestion_type"]
	if len(typed) == 0 {
		return descriptor.OfferName(suggestion)
	}
	object, _ := suggestion.(map[string]any)
	return mapfield.String(object, typed)
}
