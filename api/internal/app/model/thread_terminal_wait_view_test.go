package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestThreadTerminalWaitViewOf(t *testing.T) {
	tests := []struct {
		name   string
		source domain.AgentTerminalWait
		want   *model.ThreadTerminalWaitView
	}{
		{"not waiting", domain.AgentTerminalWait{Kind: "x"}, nil},
		{
			"waiting without answers",
			domain.AgentTerminalWait{Waiting: true, Kind: domain.AgentTerminalWaitTrust},
			&model.ThreadTerminalWaitView{Kind: domain.AgentTerminalWaitTrust},
		},
		{
			"waiting with answers",
			domain.AgentTerminalWait{
				Waiting: true,
				Kind:    domain.AgentTerminalWaitTrust,
				Answers: []domain.AgentTerminalAnswer{{ID: "yes", Label: "Yes", Keys: "1"}},
			},
			&model.ThreadTerminalWaitView{
				Kind:    domain.AgentTerminalWaitTrust,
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
