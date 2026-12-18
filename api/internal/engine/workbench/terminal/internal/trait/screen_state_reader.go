package trait

import "github.com/char2cs/crowbar/api/internal/domain"

type ScreenStateReader interface {
	ScreenState() domain.TerminalScreenState
}
