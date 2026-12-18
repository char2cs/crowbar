package chatlog_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog"
)

func TestSpeakerNamesWhoSaidIt(t *testing.T) {
	cases := []struct {
		name string
		turn domain.LedgerTurn
		want string
	}{
		{"assistant with a provider", domain.LedgerTurn{Role: "assistant", Provider: "claude", Text: "x"}, "assistant (claude): x\n\n"},
		{"assistant with no provider", domain.LedgerTurn{Role: "assistant", Text: "x"}, "assistant: x\n\n"},
		{"a user is just the user", domain.LedgerTurn{Role: "user", Provider: "claude", Text: "x"}, "user: x\n\n"},
		{"harness with a provider", domain.LedgerTurn{Role: "harness", Provider: "codex", Text: "x"}, "codex harness (injected, NOT the user): x\n\n"},
		{"harness with no provider", domain.LedgerTurn{Role: "harness", Text: "x"}, "harness (injected, NOT the user): x\n\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, chatlog.RenderTurns([]domain.LedgerTurn{tc.turn}))
		})
	}
}
