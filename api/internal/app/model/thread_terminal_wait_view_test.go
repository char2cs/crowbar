package model_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/terminal"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model"
)

func TestThreadTerminalWaitViewOf(t *testing.T) {
	tests := []struct {
		name   string
		source terminal.Wait
		want   *model.ThreadTerminalWaitView
	}{
		{"not waiting", terminal.Wait{Kind: "x"}, nil},
		{
			"waiting without answers",
			terminal.Wait{Waiting: true, Kind: terminal.WaitTrust},
			&model.ThreadTerminalWaitView{Kind: terminal.WaitTrust},
		},
		{
			"waiting with answers",
			terminal.Wait{
				Waiting: true,
				Kind:    terminal.WaitTrust,
				Answers: []terminal.Answer{{ID: "yes", Label: "Yes", Keys: "1"}},
			},
			&model.ThreadTerminalWaitView{
				Kind:    terminal.WaitTrust,
				Answers: []model.ThreadTerminalAnswerView{{ID: "yes", Label: "Yes"}},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, model.ThreadTerminalWaitViewOf(tc.source))
		})
	}
}
