package session

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

type runState struct {
	id     string
	total  int
	done   int
	counts tally.Counts
}
