package page

import (
	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
)

type Query struct {
	Source string
	After  int64
	Limit  int
	Filter func(journal.LogFact) bool
}
