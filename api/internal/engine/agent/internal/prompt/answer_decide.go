package prompt

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

const (
	refusalKeyDecline = "decline"
	refusalKeyDeny    = "deny"
	denialPreface     = "The user denied this request and said: "
	denialSaid        = " and said: "
)

func Decide(
	choice domain.ActivityChoice,
	optionIDs []string,
	reason string,
	content []byte,
) (
	decision model.AnswerDecision,
	err error,
) {
	if len(optionIDs) == 0 {
		return model.AnswerDecision{}, ErrNoAnswerPick
	}
	answers, err := choice.ResolvePicks(optionIDs)
	if err != nil {
		return model.AnswerDecision{}, fmt.Errorf("%w: %w", ErrBadPick, err)
	}
	decision = model.AnswerDecision{Reason: reason, Content: content}
	if len(answers) == 0 {
		decision.Key = optionIDs[0]
		return decision, nil
	}
	decision.Key, err = decisionKey(answers)
	if err != nil {
		return model.AnswerDecision{}, err
	}
	return shaped(decision, answers, optionIDs), nil
}

func RefusalKey(
	event string,
) string {
	if event == model.HookElicitation {
		return refusalKeyDecline
	}
	return refusalKeyDeny
}

func shaped(
	decision model.AnswerDecision,
	answers []domain.ChoiceAnswer,
	optionIDs []string,
) model.AnswerDecision {
	switch decision.Key {
	case model.ChoiceOptionDeny:
		said := strings.TrimSpace(decision.Reason)
		decision.Reason = strings.TrimSuffix(denialPreface+said, denialSaid)
	case model.ChoiceOptionSuggestion:
		decision.Picked = optionIDs
	case model.ChoiceOptionAnswer:
		decision.Answers = answersByQuestion(answers)
	}
	return decision
}

func decisionKey(
	answers []domain.ChoiceAnswer,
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
	picked []domain.ActivityChoiceOption,
) (
	kind string,
	err error,
) {
	kind = key
	for _, option := range picked {
		if kind != "" && kind != option.Kind {
			return "", ErrMixedPicks
		}
		kind = option.Kind
	}
	return kind, nil
}

func answersByQuestion(
	answers []domain.ChoiceAnswer,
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
	answer domain.ChoiceAnswer,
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
