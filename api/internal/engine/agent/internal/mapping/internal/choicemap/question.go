package choicemap

import (
	"strconv"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapfield"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapvalue"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

const maxChoiceQuestions = 32

func questionChoice(
	fields descriptor.FieldMap,
	questions []map[string]any,
	promptID string,
	toolName string,
) (prompt *model.ChoicePrompt) {
	prompt = &model.ChoicePrompt{
		Kind:     model.ChoiceQuestion,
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
) model.PromptQuestion {
	multi, _ := mapfield.Bool(question, fields["question_multi"])
	id := mapfield.String(question, fields["question_id"])
	if id == "" {
		id = "q" + strconv.Itoa(index)
	}
	return model.PromptQuestion{
		ID:      id,
		Title:   mapfield.String(question, fields["question_title"]),
		Text:    mapfield.String(question, fields["question_text"]),
		Multi:   multi,
		Options: answerOptions(fields, question, id),
	}
}

func answerOptions(
	fields descriptor.FieldMap,
	question map[string]any,
	questionID string,
) (out []model.ChoiceOption) {
	options := make([]model.ChoiceOption, 0)
	for _, option := range mapvalue.Objects(question, fields["question_options"]) {
		options = append(options, model.ChoiceOption{
			Label:       mapfield.String(option, fields["option_label"]),
			Description: mapfield.String(option, fields["option_description"]),
		})
	}
	for _, label := range mapvalue.Strings(question, fields["question_choices"]) {
		options = append(options, model.ChoiceOption{Label: label})
	}
	for i, option := range options[:min(len(options), maxChoiceOptions)] {
		option.ID = questionID + "-answer-" + strconv.Itoa(i)
		option.Kind = model.ChoiceOptionAnswer
		out = append(out, option)
	}
	return out
}
