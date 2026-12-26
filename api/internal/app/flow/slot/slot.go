package slot

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/courier"
	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/courier/port"
)

func New(
	folders port.Folders,
	extensions port.Extensions,
	caller port.Caller,
	signals port.Signals,
	revisions port.Revisions,
	clock port.Clock,
) Courier {
	return courier.New(folders, extensions, caller, signals, revisions, clock)
}
