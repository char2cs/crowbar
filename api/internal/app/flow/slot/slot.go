package slot

import (
	"sync"
	"time"
)

const (
	surfaceFooter = "new-thread.footer"
	footerBudget  = 150 * time.Millisecond
)

type Slot struct {
	folders    Folders
	extensions Extensions
	caller     Caller
	signals    Signals
	revisions  Revisions
	clock      Clock

	calls sync.WaitGroup
}

func New(
	folders Folders,
	extensions Extensions,
	caller Caller,
	signals Signals,
	revisions Revisions,
	clock Clock,
) *Slot {
	return &Slot{
		folders:    folders,
		extensions: extensions,
		caller:     caller,
		signals:    signals,
		revisions:  revisions,
		clock:      clock,
	}
}
