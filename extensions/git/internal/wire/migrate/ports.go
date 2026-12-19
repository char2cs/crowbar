package migrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/migrate"
)

type Ports struct {
	Handoff   migrate.Handoff
	Store     migrate.Store
	Threads   Threads
	Allocator migrate.Allocator
	Notices   migrate.Notices
}
