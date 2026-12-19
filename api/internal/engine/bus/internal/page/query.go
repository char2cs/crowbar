package page

import (
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type Query struct {
	Source string
	After  int64
	Limit  int
	Filter func(event.LogFact) bool
}
