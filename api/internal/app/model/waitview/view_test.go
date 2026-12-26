package waitview_test

import (
	"testing"

	domainwait "github.com/char2cs/crowbar/api/internal/domain/terminal/wait"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/waitview"
)

func TestThreadTerminalWaitViewOf(t *testing.T) {
	tests := []struct {
		name   string
		source domainwait.State
		want   *waitview.View
	}{
		{"not waiting", domainwait.State{Kind: "x"}, nil},
		{
			"waiting without answers",
			domainwait.State{Waiting: true, Kind: domainwait.Trust},
			&waitview.View{Kind: domainwait.Trust},
		},
		{
			"waiting with answers",
			domainwait.State{
				Waiting: true,
				Kind:    domainwait.Trust,
				Answers: []domainwait.Answer{{ID: "yes", Label: "Yes", Keys: "1"}},
			},
			&waitview.View{
				Kind:    domainwait.Trust,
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
