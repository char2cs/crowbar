package payload

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	modelchoice "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"

	"github.com/char2cs/crowbar/api/internal/domain/activity"
)

const maxAskInput = 16 << 10

func AskOf(
	ev canonical.Event,
) (
	ask session.Ask,
	err error,
) {
	ask = session.Ask{Event: ev.Kind}
	if ev.Interrupt != nil {
		ask.Detail = ev.Interrupt.Detail
	}
	choice := ev.Choice
	if choice == nil {
		return ask, nil
	}
	ask.Kind, ask.PromptID, ask.ToolName = choice.Kind, choice.PromptID, choice.ToolName
	ask.Title, ask.Question, ask.Mode, ask.Multi = choice.Title, choice.Question, choice.Mode, choice.Multi
	ask.ToolTarget, ask.MCPServer = choice.ToolTarget, choice.MCPServer
	if ask.ToolInput, ask.ToolInputTruncated, err = askInput(choice.ToolInput); err != nil {
		return ask, fmt.Errorf("transcript: ask input: %w", err)
	}
	if err = askChoices(&ask, choice); err != nil {
		return ask, err
	}
	if json.Valid(choice.Schema) {
		ask.Schema = json.RawMessage(choice.Schema)
	}
	return ask, nil
}

func askChoices(
	ask *session.Ask,
	choice *modelchoice.Prompt,
) (
	err error,
) {
	if len(choice.Options) > 0 {
		if ask.Options, err = json.Marshal(choiceOptions(choice.Options)); err != nil {
			return fmt.Errorf("transcript: ask options: %w", err)
		}
	}
	if len(choice.Questions) > 0 {
		if ask.Questions, err = json.Marshal(choiceQuestions(choice.Questions)); err != nil {
			return fmt.Errorf("transcript: ask questions: %w", err)
		}
	}
	return nil
}

func askInput(
	input []byte,
) (
	quoted json.RawMessage,
	truncated bool,
	err error,
) {
	if len(input) == 0 {
		return nil, false, nil
	}
	if whole, err := json.Marshal(json.RawMessage(input)); err == nil && len(whole) <= maxAskInput {
		return whole, false, nil
	}
	text := string(input)
	for n := min(len(text), maxAskInput); ; {
		lead, err := json.Marshal(cut(text, n))
		if err != nil {
			return nil, false, fmt.Errorf("transcript: quote ask input: %w", err)
		}
		if len(lead) <= maxAskInput {
			return lead, n < len(text), nil
		}
		n = n * maxAskInput / len(lead)
	}
}

func choiceQuestions(
	in []modelchoice.Question,
) (
	out []activity.ChoiceQuestion,
) {
	out = make([]activity.ChoiceQuestion, 0, len(in))
	for _, question := range in {
		out = append(out, activity.ChoiceQuestion{
			ID: question.ID, Title: question.Title, Text: question.Text,
			Multi: question.Multi, Options: choiceOptions(question.Options),
		})
	}
	return out
}

func choiceOptions(
	in []modelchoice.Option,
) (
	out []activity.ChoiceOption,
) {
	if len(in) == 0 {
		return nil
	}
	out = make([]activity.ChoiceOption, 0, len(in))
	for _, option := range in {
		out = append(out, activity.ChoiceOption{
			ID: option.ID, Kind: option.Kind, Label: option.Label,
			Description: option.Description, Reason: option.Reason,
		})
	}
	return out
}
