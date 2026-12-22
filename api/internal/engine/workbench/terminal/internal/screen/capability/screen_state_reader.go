package capability

import (
	"github.com/char2cs/crowbar/api/internal/domain/terminal"
)

type ScreenStateReader interface {
	ScreenState() terminal.ScreenState
}
