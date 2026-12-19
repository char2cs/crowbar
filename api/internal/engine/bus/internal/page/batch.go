package page

import (
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type Batch struct {
	Facts  []event.LogFact
	Resync []Marker
	Next   int64
}
