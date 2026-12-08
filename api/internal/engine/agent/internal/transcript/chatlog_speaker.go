package transcript

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func speaker(
	t domain.LedgerTurn,
) string {
	switch t.Role {
	case domain.TurnRoleAssistant:
		if t.Provider != "" {
			return fmt.Sprintf("assistant (%s)", t.Provider)
		}
	case domain.TurnRoleHarness:
		if t.Provider != "" {
			return fmt.Sprintf("%s harness (injected, NOT the user)", t.Provider)
		}
		return "harness (injected, NOT the user)"
	}
	return t.Role
}
