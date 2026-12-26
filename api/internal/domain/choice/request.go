package choice

import (
	"fmt"
	"slices"
	"time"
)

const (
	KindPermission  = "tool_permission"
	KindQuestion    = "question"
	KindElicitation = "elicitation"
)

const (
	OptionAnswer     = "answer"
	OptionAllow      = "allow"
	OptionDeny       = "deny"
	OptionSuggestion = "suggestion"
)

const (
	ResolutionProceeded = "proceeded"
	ResolutionRefused   = "refused"
)

type Request struct {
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

	Title    string   `json:"title,omitempty"`
	Question string   `json:"question,omitempty"`
	Mode     string   `json:"mode,omitempty"`
	Multi    bool     `json:"multi,omitempty"`
	Options  []Option `json:"options,omitempty"`

	Questions []Question `json:"questions,omitempty"`

	Schema string `json:"schema,omitempty"`

	At time.Time `json:"at"`
}

func (c Request) AskedQuestions() []Question {
	if len(c.Questions) > 0 {
		return c.Questions
	}
	if len(c.Options) == 0 {
		return nil
	}
	question := Question{ID: "q0", Multi: c.Multi, Options: c.Options}
	if c.Kind == KindQuestion {
		question.Title, question.Text = c.Title, c.Question
	}
	return []Question{question}
}

func (c Request) ResolvePicks(optionIDs []string) (
	answers []Answer,
	err error,
) {
	questions := c.AskedQuestions()
	if len(questions) == 0 {
		return nil, nil
	}

	answers = make([]Answer, len(questions))
	for i, question := range questions {
		answers[i] = Answer{Question: question}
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
	answers []Answer,
	optionIDs []string,
) error {
	questions := make([]Question, len(answers))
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
	questions []Question,
	id string,
) (
	int,
	Option,
	bool,
) {
	for i, question := range questions {
		at := slices.IndexFunc(question.Options, func(option Option) bool {
			return option.ID == id
		})
		if at >= 0 {
			return i, question.Options[at], true
		}
	}
	return 0, Option{}, false
}

func validateAnswer(a Answer) error {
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

func questionName(q Question) string {
	switch {
	case q.Text != "":
		return fmt.Sprintf("%q", q.Text)
	case q.Title != "":
		return fmt.Sprintf("%q", q.Title)
	default:
		return "this prompt"
	}
}

func (q Question) AnswerKey() string {
	if q.Text != "" {
		return q.Text
	}
	return q.Title
}
