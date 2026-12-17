package domain

import (
	"fmt"
	"slices"
	"time"
)

const (
	TurnRoleUser = "user"

	TurnRoleAssistant = "assistant"

	TurnRoleHarness = "harness"

	TurnRoleNotice = "notice"
)

const (
	ToolStatusOK       = "ok"
	ToolStatusError    = "error"
	ToolStatusDeclined = "declined"
)

const (
	ChoiceKindPermission  = "tool_permission"
	ChoiceKindQuestion    = "question"
	ChoiceKindElicitation = "elicitation"
)

const (
	ChoiceOptionAnswer     = "answer"
	ChoiceOptionAllow      = "allow"
	ChoiceOptionDeny       = "deny"
	ChoiceOptionSuggestion = "suggestion"
)

const (
	ChoiceResolutionProceeded = "proceeded"
	ChoiceResolutionRefused   = "refused"
)

type ActivityChoice struct {
	ID     string `json:"id"`
	TurnID string `json:"turnId"`
	ChatID string `json:"chatId"`
	Seq    int64  `json:"seq"`

	Kind string `json:"kind"`

	PromptID string `json:"promptId,omitempty"`

	ToolID     string `json:"toolId,omitempty"`
	ToolName   string `json:"toolName,omitempty"`
	ToolTarget string `json:"toolTarget,omitempty"`
	MCPServer  string `json:"mcpServer,omitempty"`

	Title    string                 `json:"title,omitempty"`
	Question string                 `json:"question,omitempty"`
	Mode     string                 `json:"mode,omitempty"`
	Multi    bool                   `json:"multi,omitempty"`
	Options  []ActivityChoiceOption `json:"options,omitempty"`

	Questions []ActivityChoiceQuestion `json:"questions,omitempty"`

	Schema string `json:"schema,omitempty"`

	At time.Time `json:"at"`
}

func (c ActivityChoice) AskedQuestions() []ActivityChoiceQuestion {
	if len(c.Questions) > 0 {
		return c.Questions
	}
	if len(c.Options) == 0 {
		return nil
	}
	question := ActivityChoiceQuestion{ID: "q0", Multi: c.Multi, Options: c.Options}
	if c.Kind == ChoiceKindQuestion {
		question.Title, question.Text = c.Title, c.Question
	}
	return []ActivityChoiceQuestion{question}
}

func (c ActivityChoice) ResolvePicks(optionIDs []string) (
	answers []ChoiceAnswer,
	err error,
) {
	questions := c.AskedQuestions()
	if len(questions) == 0 {
		return nil, nil
	}

	answers = make([]ChoiceAnswer, len(questions))
	for i, question := range questions {
		answers[i] = ChoiceAnswer{Question: question}
	}
	if err = recordPicks(answers, optionIDs); err != nil {
		return nil, err
	}
	for _, answer := range answers {
		if err = validateAnswer(answer); err != nil {
			return nil, err
		}
	}
	return answers, nil
}

func recordPicks(
	answers []ChoiceAnswer,
	optionIDs []string,
) error {
	questions := make([]ActivityChoiceQuestion, len(answers))
	for i, answer := range answers {
		questions[i] = answer.Question
	}
	seen := make(map[string]bool, len(optionIDs))
	for _, id := range optionIDs {
		at, option, offered := findOption(questions, id)
		if !offered {
			return fmt.Errorf("%q is not an option on this prompt", id)
		}
		if seen[id] {
			return fmt.Errorf("%q was picked more than once", id)
		}
		seen[id] = true
		answers[at].Picked = append(answers[at].Picked, option)
	}
	return nil
}

func findOption(
	questions []ActivityChoiceQuestion,
	id string,
) (
	int,
	ActivityChoiceOption,
	bool,
) {
	for i, question := range questions {
		at := slices.IndexFunc(question.Options, func(option ActivityChoiceOption) bool {
			return option.ID == id
		})
		if at >= 0 {
			return i, question.Options[at], true
		}
	}
	return 0, ActivityChoiceOption{}, false
}

func validateAnswer(a ChoiceAnswer) error {
	switch {
	case len(a.Picked) == 0:
		return fmt.Errorf("%s has no answer, and every question must be answered",
			questionName(a.Question))
	case len(a.Picked) > 1 && !a.Question.Multi:
		return fmt.Errorf("%s takes one answer, got %d",
			questionName(a.Question), len(a.Picked))
	}
	return nil
}

func questionName(q ActivityChoiceQuestion) string {
	switch {
	case q.Text != "":
		return fmt.Sprintf("%q", q.Text)
	case q.Title != "":
		return fmt.Sprintf("%q", q.Title)
	default:
		return "this prompt"
	}
}

func (q ActivityChoiceQuestion) AnswerKey() string {
	if q.Text != "" {
		return q.Text
	}
	return q.Title
}
