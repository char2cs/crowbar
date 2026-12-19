package model

import (
	"github.com/char2cs/crowbar/api/internal/domain/terminal"
)

type ThreadTerminalWaitView struct {
	Kind    string                     `json:"kind,omitempty"`
	Answers []ThreadTerminalAnswerView `json:"answers,omitempty"`
}

func ThreadTerminalWaitViewOf(
	source terminal.Wait,
) (
	view *ThreadTerminalWaitView,
) {
	if !source.Waiting {
		return nil
	}
	view = &ThreadTerminalWaitView{Kind: source.Kind}
	for _, answer := range source.Answers {
		view.Answers = append(view.Answers, ThreadTerminalAnswerView{ID: answer.ID, Label: answer.Label})
	}
	return view
}
