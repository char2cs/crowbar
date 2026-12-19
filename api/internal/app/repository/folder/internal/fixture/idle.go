package fixture

import (
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Idle struct{}

func (Idle) IsWorking(
	_ thread.ID,
) bool {
	return false
}
