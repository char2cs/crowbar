package terminal

import (
	"context"
	"time"

	terminalaccess "github.com/char2cs/crowbar/api/internal/app/access/terminal"
)

type scope struct {
	create func(ctx context.Context, id string, profileID string) (string, error)
	list   func(id string, now time.Time) []sessionBody
}

func threadScope(
	launcher terminalaccess.Launcher,
	roster terminalaccess.Roster,
) scope {
	return scope{
		create: launcher.CreateForThread,
		list: func(
			id string,
			now time.Time,
		) []sessionBody {
			return bodiesOf(roster.ForThread(id), id, now)
		},
	}
}

func spaceScope(
	launcher terminalaccess.Launcher,
	roster terminalaccess.Roster,
) scope {
	return scope{
		create: launcher.CreateForSpace,
		list: func(
			id string,
			now time.Time,
		) []sessionBody {
			return bodiesOf(roster.ForSpace(id), "", now)
		},
	}
}
