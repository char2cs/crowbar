package courier

import (
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/courier/port"
)

const (
	surfaceFooter = "new-thread.footer"
	footerBudget  = 150 * time.Millisecond
)

type postal struct {
	folders    port.Folders
	extensions port.Extensions
	caller     port.Caller
	signals    port.Signals
	revisions  port.Revisions
	clock      port.Clock

	calls sync.WaitGroup
}

func New(
	folders port.Folders,
	extensions port.Extensions,
	caller port.Caller,
	signals port.Signals,
	revisions port.Revisions,
	clock port.Clock,
) Courier {
	return &postal{
		folders:    folders,
		extensions: extensions,
		caller:     caller,
		signals:    signals,
		revisions:  revisions,
		clock:      clock,
	}
}
