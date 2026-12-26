package payload

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	modelchoice "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"

	"github.com/char2cs/crowbar/api/internal/domain/choice"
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
	prompted := ev.Choice
	if prompted == nil {
		return ask, nil
	}
	ask.Kind, ask.PromptID, ask.ToolName = prompted.Kind, prompted.PromptID, prompted.ToolName
	ask.Title, ask.Question, ask.Mode, ask.Multi = prompted.Title, prompted.Question, prompted.Mode, prompted.Multi
	ask.ToolTarget, ask.MCPServer = prompted.ToolTarget, prompted.MCPServer
	if ask.ToolInput, ask.ToolInputTruncated, err = askInput(prompted.ToolInput); err != nil {
		return ask, fmt.Errorf("transcript: ask input: %w", err)
	}
	if err = askChoices(&ask, prompted); err != nil {
		return ask, err
	}
	if json.Valid(prompted.Schema) {
		ask.Schema = json.RawMessage(prompted.Schema)
	}
	return ask, nil
}

func askChoices(
	ask *session.Ask,
	prompted *modelchoice.Prompt,
) (
	err error,
) {
	if len(prompted.Options) > 0 {
		if ask.Options, err = json.Marshal(choiceOptions(prompted.Options)); err != nil {
			return fmt.Errorf("transcript: ask options: %w", err)
		}
	}
	if len(prompted.Questions) > 0 {
		if ask.Questions, err = json.Marshal(choiceQuestions(prompted.Questions)); err != nil {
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
	out []choice.Question,
) {
	out = make([]choice.Question, 0, len(in))
	for _, question := range in {
		out = append(out, choice.Question{
			ID: question.ID, Title: question.Title, Text: question.Text,
			Multi: question.Multi, Options: choiceOptions(question.Options),
		})
	}
	return out
}

func choiceOptions(
	in []modelchoice.Option,
) (
	out []choice.Option,
) {
	if len(in) == 0 {
		return nil
	}
	out = make([]choice.Option, 0, len(in))
	for _, option := range in {
		out = append(out, choice.Option{
			ID: option.ID, Kind: option.Kind, Label: option.Label,
			Description: option.Description, Reason: option.Reason,
		})
	}
	return out
}
