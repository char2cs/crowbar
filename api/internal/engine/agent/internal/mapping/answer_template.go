package mapping

import (
	"encoding/json"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/choice"
)

const (
	toolInputField = "tool_input"

	emptyObjectJSON = "{}"
	emptyListJSON   = "[]"
	emptyStringJSON = `""`
	nullJSON        = "null"
)

func (r AnswerRenderer) replacer(
	event descriptor.AnswerEventSpec,
	canonical string,
	raw []byte,
	decision answer.Decision,
) *strings.Replacer {
	picked := r.pickedSuggestions(canonical, raw, decision.Picked)
	return strings.NewReplacer(
		"{answers_json}", encode(decision.Answers, emptyObjectJSON),
		"{reason_json}", encode(decision.Reason, emptyStringJSON),
		"{content_json}", rawJSON(decision.Content, emptyObjectJSON),
		"{tool_input_json}", r.toolInput(event, canonical, raw, decision.Answers),
		"{suggestions_json}", encode(picked, emptyListJSON),
		"{suggestion_json}", encode(first(picked), nullJSON),
	)
}

func (r AnswerRenderer) pickedSuggestions(
	canonical string,
	raw []byte,
	picked []string,
) (
	out []any,
) {
	out = []any{}
	_, declared := r.descriptor.EventFields(canonical)
	var decoded map[string]any
	nothingToOffer := !declared || len(picked) == 0
	if nothingToOffer || json.Unmarshal(raw, &decoded) != nil {
		return out
	}
	offered := EventSuggestions(r.descriptor, canonical, decoded)
	for _, id := range picked {
		index, ok := choice.SuggestionIndex(id)
		if ok && index < len(offered) {
			out = append(out, offered[index])
		}
	}
	return out
}

func (r AnswerRenderer) toolInput(
	event descriptor.AnswerEventSpec,
	canonical string,
	raw []byte,
	answers map[string]any,
) string {
	merged := r.declaredToolInput(canonical, raw)
	if event.AnswersInto != "" && len(answers) > 0 {
		merged[event.AnswersInto] = answers
	}
	return encode(merged, emptyObjectJSON)
}

func (r AnswerRenderer) declaredToolInput(
	canonical string,
	raw []byte,
) map[string]any {
	fields, declared := r.descriptor.EventFields(canonical)
	if !declared || len(raw) == 0 {
		return map[string]any{}
	}
	var decoded map[string]any
	if json.Unmarshal(raw, &decoded) != nil {
		return map[string]any{}
	}
	sub := Object(decoded, fields[toolInputField])
	if sub == nil {
		return map[string]any{}
	}
	return sub
}

func first(picked []any) any {
	if len(picked) == 0 {
		return nil
	}
	return picked[0]
}

func encode(
	value any,
	fallback string,
) string {
	data, err := json.Marshal(value)
	if err != nil {
		return fallback
	}
	return string(data)
}

func rawJSON(
	data []byte,
	fallback string,
) string {
	if len(data) == 0 || !json.Valid(data) {
		return fallback
	}
	return string(data)
}
