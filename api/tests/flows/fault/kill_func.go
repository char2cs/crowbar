package fault

import "github.com/char2cs/crowbar/api/tests/flows/engine"

type KillFunc func(pgid int) error

func KillGroup(
	pgid int,
) error {
	return engine.KillGroup(pgid)
}
