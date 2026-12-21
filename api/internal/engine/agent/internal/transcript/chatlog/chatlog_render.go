package chatlog

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
)

func RenderTurns(
	turns []chat.LedgerTurn,
) string {
	var b strings.Builder
	for _, t := range turns {
		b.WriteString(speaker(t))
		b.WriteString(": ")
		b.WriteString(t.Text)
		b.WriteString("\n\n")
	}
	return b.String()
}

func speaker(
	t chat.LedgerTurn,
) string {
	switch t.Role {
	case chat.TurnRoleAssistant:
		if t.Provider != "" {
			return fmt.Sprintf("assistant (%s)", t.Provider)
		}
	case chat.TurnRoleHarness:
		if t.Provider != "" {
			return fmt.Sprintf("%s harness (injected, NOT the user)", t.Provider)
		}
		return "harness (injected, NOT the user)"
	}
	return t.Role
}
