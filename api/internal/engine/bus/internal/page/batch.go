package page

import (
	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
)

type Batch struct {
	Facts  []journal.LogFact
	Resync []Marker
	Next   int64
}
