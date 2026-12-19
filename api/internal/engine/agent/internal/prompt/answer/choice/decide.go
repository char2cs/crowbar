package choice

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer/refusal"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/activity"
	modelanswer "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"
	modelchoice "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/choice"
)

const (
	denialPreface = "The user denied this request and said: "
	denialSaid    = " and said: "
)

func Decide(
	choice activity.Choice,
	optionIDs []string,
	reason string,
	content []byte,
) (
	decision modelanswer.Decision,
	err error,
) {
	if len(optionIDs) == 0 {
		return modelanswer.Decision{}, refusal.ErrNoAnswerPick
	}
	answers, err := choice.ResolvePicks(optionIDs)
	if err != nil {
		return modelanswer.Decision{}, fmt.Errorf("%w: %w", refusal.ErrBadPick, err)
	}
	decision = modelanswer.Decision{Reason: reason, Content: content}
	if len(answers) == 0 {
		decision.Key = optionIDs[0]
		return decision, nil
	}
	decision.Key, err = decisionKey(answers)
	if err != nil {
		return modelanswer.Decision{}, err
	}
	return shaped(decision, answers, optionIDs), nil
}

func shaped(
	decision modelanswer.Decision,
	answers []modelchoice.Answer,
	optionIDs []string,
) modelanswer.Decision {
	switch decision.Key {
	case modelchoice.OptionDeny:
		said := strings.TrimSpace(decision.Reason)
		decision.Reason = strings.TrimSuffix(denialPreface+said, denialSaid)
	case modelchoice.OptionSuggestion:
		decision.Picked = optionIDs
	case modelchoice.OptionAnswer:
		decision.Answers = answersByQuestion(answers)
	}
	return decision
}

func decisionKey(
	answers []modelchoice.Answer,
) (
	key string,
	err error,
) {
	for _, answer := range answers {
		key, err = pickedKind(key, answer.Picked)
		if err != nil {
			return "", err
		}
	}
	return key, nil
}

func pickedKind(
	key string,
	picked []activity.ChoiceOption,
) (
	kind string,
	err error,
) {
	kind = key
	for _, option := range picked {
		if kind != "" && kind != option.Kind {
			return "", refusal.ErrMixedPicks
		}
		kind = option.Kind
	}
	return kind, nil
}

func answersByQuestion(
	answers []modelchoice.Answer,
) (
	out map[string]any,
) {
	out = make(map[string]any, len(answers))
	for _, answer := range answers {
		key := answer.Question.AnswerKey()
		if key == "" {
			continue
		}
		out[key] = answerValue(answer)
	}
	return out
}

func answerValue(
	answer modelchoice.Answer,
) any {
	labels := make([]any, 0, len(answer.Picked))
	for _, option := range answer.Picked {
		labels = append(labels, option.Label)
	}
	if answer.Question.Multi || len(labels) != 1 {
		return labels
	}
	return labels[0]
}
