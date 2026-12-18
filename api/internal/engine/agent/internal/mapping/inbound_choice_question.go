package mapping

import (
	"strconv"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/choice"
)

const maxChoiceQuestions = 32

func questionChoice(
	fields descriptor.FieldMap,
	questions []map[string]any,
	promptID string,
	toolName string,
) (prompt *choice.Prompt) {
	prompt = &choice.Prompt{
		Kind:     choice.Question,
		PromptID: promptID,
		ToolName: toolName,
	}
	if len(questions) > maxChoiceQuestions {
		return prompt
	}
	for i, question := range questions {
		prompt.Questions = append(prompt.Questions, choiceQuestion(fields, question, i))
	}
	if len(prompt.Questions) == 1 {
		prompt.Title = prompt.Questions[0].Title
		prompt.Question = prompt.Questions[0].Text
	}
	return prompt
}

func choiceQuestion(
	fields descriptor.FieldMap,
	question map[string]any,
	index int,
) choice.PromptQuestion {
	multi, _ := Bool(question, fields["question_multi"])
	id := String(question, fields["question_id"])
	if id == "" {
		id = "q" + strconv.Itoa(index)
	}
	return choice.PromptQuestion{
		ID:      id,
		Title:   String(question, fields["question_title"]),
		Text:    String(question, fields["question_text"]),
		Multi:   multi,
		Options: answerOptions(fields, question, id),
	}
}

func answerOptions(
	fields descriptor.FieldMap,
	question map[string]any,
	questionID string,
) (out []choice.Option) {
	options := make([]choice.Option, 0)
	for _, option := range Objects(question, fields["question_options"]) {
		options = append(options, choice.Option{
			Label:       String(option, fields["option_label"]),
			Description: String(option, fields["option_description"]),
		})
	}
	for _, label := range Strings(question, fields["question_choices"]) {
		options = append(options, choice.Option{Label: label})
	}
	for i, option := range options[:min(len(options), maxChoiceOptions)] {
		option.ID = questionID + "-answer-" + strconv.Itoa(i)
		option.Kind = choice.OptionAnswer
		out = append(out, option)
	}
	return out
}
