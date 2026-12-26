package choicemap

import (
	"strconv"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/payload"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const maxChoiceQuestions = 32

func questionChoice(
	source payload.Payload[descriptor.Expr],
	questions []map[string]any,
	promptID string,
	toolName string,
) (prompt *choice.Prompt) {
	prompt = &choice.Prompt{
		Kind:     choice.KindQuestion,
		PromptID: promptID,
		ToolName: toolName,
	}
	if len(questions) > maxChoiceQuestions {
		return prompt
	}
	for i, question := range questions {
		prompt.Questions = append(prompt.Questions, choiceQuestion(source, question, i))
	}
	if len(prompt.Questions) == 1 {
		prompt.Title = prompt.Questions[0].Title
		prompt.Question = prompt.Questions[0].Text
	}
	return prompt
}

func choiceQuestion(
	source payload.Payload[descriptor.Expr],
	question map[string]any,
	index int,
) choice.Question {
	row := source.Over(question)
	fields := source.Fields
	multi, _ := row.Bool(fields["question_multi"])
	id := row.String(fields["question_id"])
	if id == "" {
		id = "q" + strconv.Itoa(index)
	}
	return choice.Question{
		ID:      id,
		Title:   row.String(fields["question_title"]),
		Text:    row.String(fields["question_text"]),
		Multi:   multi,
		Options: answerOptions(source, question, id),
	}
}

func answerOptions(
	source payload.Payload[descriptor.Expr],
	question map[string]any,
	questionID string,
) (out []choice.Option) {
	row := source.Over(question)
	fields := source.Fields
	options := make([]choice.Option, 0)
	for _, option := range row.Objects(fields["question_options"]) {
		options = append(options, choice.Option{
			Label:       source.Over(option).String(fields["option_label"]),
			Description: source.Over(option).String(fields["option_description"]),
		})
	}
	for _, label := range row.Strings(fields["question_choices"]) {
		options = append(options, choice.Option{Label: label})
	}
	for i, option := range options[:min(len(options), maxChoiceOptions)] {
		option.ID = questionID + "-answer-" + strconv.Itoa(i)
		option.Kind = choice.OptionAnswer
		out = append(out, option)
	}
	return out
}
