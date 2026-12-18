package migrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/record"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/report"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/thread"
)

type Ports struct {
	Handoff   record.Handoff
	Store     record.Store
	Threads   Threads
	Allocator thread.Allocator
	Notices   report.Notices
}
