package waitview_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/terminal"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/waitview"
)

func TestThreadTerminalWaitViewOf(t *testing.T) {
	tests := []struct {
		name   string
		source terminal.Wait
		want   *waitview.View
	}{
		{"not waiting", terminal.Wait{Kind: "x"}, nil},
		{
			"waiting without answers",
			terminal.Wait{Waiting: true, Kind: terminal.WaitTrust},
			&waitview.View{Kind: terminal.WaitTrust},
		},
		{
			"waiting with answers",
			terminal.Wait{
				Waiting: true,
				Kind:    terminal.WaitTrust,
				Answers: []terminal.Answer{{ID: "yes", Label: "Yes", Keys: "1"}},
			},
			&waitview.View{
				Kind:    terminal.WaitTrust,
				Answers: []waitview.AnswerView{{ID: "yes", Label: "Yes"}},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, waitview.ViewOf(tc.source))
		})
	}
}
