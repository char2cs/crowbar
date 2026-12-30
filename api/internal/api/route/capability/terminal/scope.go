package terminal

import (
	"context"
	"time"

	terminallauncher "github.com/char2cs/crowbar/api/internal/app/access/terminal/launcher"
	terminalroster "github.com/char2cs/crowbar/api/internal/app/access/terminal/roster"
)

type scope struct {
	create func(ctx context.Context, id, profileID string) (string, error)
	list   func(id string, now time.Time) []sessionBody
}

func threadScope(
	launcher terminallauncher.Launcher,
	roster terminalroster.Roster,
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
	launcher terminallauncher.Launcher,
	roster terminalroster.Roster,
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

func rowScope(
	launcher terminallauncher.Launcher,
	roster terminalroster.Roster,
) scope {
	return scope{
		create: launcher.CreateForRow,
		list: func(
			id string,
			now time.Time,
		) []sessionBody {
			return bodiesOf(roster.ForRow(id), "", now)
		},
	}
}
