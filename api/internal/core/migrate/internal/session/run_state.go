package session

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/count"
)

type runState struct {
	id     string
	total  int
	done   int
	counts count.Counts
}
