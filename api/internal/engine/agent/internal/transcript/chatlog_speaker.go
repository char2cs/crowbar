package transcript

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
)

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
