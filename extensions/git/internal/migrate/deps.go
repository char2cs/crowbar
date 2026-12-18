package migrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/record"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/report"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/thread"
)

type Deps struct {
	Handoff   record.Handoff
	Store     record.Store
	Threads   thread.Threads
	Allocator thread.Allocator
	Keys      record.Keys
	Notices   report.Notices
}
