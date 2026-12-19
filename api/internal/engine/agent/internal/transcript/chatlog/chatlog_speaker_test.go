package chatlog_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog"
)

func TestSpeakerNamesWhoSaidIt(t *testing.T) {
	cases := []struct {
		name string
		turn chat.LedgerTurn
		want string
	}{
		{"assistant with a provider", chat.LedgerTurn{Role: "assistant", Provider: "claude", Text: "x"}, "assistant (claude): x\n\n"},
		{"assistant with no provider", chat.LedgerTurn{Role: "assistant", Text: "x"}, "assistant: x\n\n"},
		{"a user is just the user", chat.LedgerTurn{Role: "user", Provider: "claude", Text: "x"}, "user: x\n\n"},
		{"harness with a provider", chat.LedgerTurn{Role: "harness", Provider: "codex", Text: "x"}, "codex harness (injected, NOT the user): x\n\n"},
		{"harness with no provider", chat.LedgerTurn{Role: "harness", Text: "x"}, "harness (injected, NOT the user): x\n\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, chatlog.RenderTurns([]chat.LedgerTurn{tc.turn}))
		})
	}
}
