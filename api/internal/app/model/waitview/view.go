package waitview

import (
	"github.com/char2cs/crowbar/api/internal/domain/terminal"
)

type View struct {
	Kind    string       `json:"kind,omitempty"`
	Answers []AnswerView `json:"answers,omitempty"`
}

func ViewOf(
	source terminal.Wait,
) (
	view *View,
) {
	if !source.Waiting {
		return nil
	}
	view = &View{Kind: source.Kind}
	for _, answer := range source.Answers {
		view.Answers = append(view.Answers, AnswerView{ID: answer.ID, Label: answer.Label})
	}
	return view
}
