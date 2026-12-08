package migration

import "github.com/char2cs/crowbar/api/internal/core/migrate"

type threadItem struct {
	key    string
	counts migrate.Counts
	write  ThreadWrite
}
