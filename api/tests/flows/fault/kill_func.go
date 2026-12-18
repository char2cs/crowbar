package fault

import (
	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"
)

type KillFunc func(pgid int) error

func KillGroup(
	pgid int,
) error {
	return reap.KillGroup(pgid)
}
