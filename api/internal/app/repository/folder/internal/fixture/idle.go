package fixture

import "github.com/char2cs/crowbar/api/internal/domain"

type Idle struct{}

func (Idle) IsWorking(
	_ domain.ThreadID,
) bool {
	return false
}
