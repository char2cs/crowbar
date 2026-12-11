package log

import "github.com/char2cs/crowbar/api/internal/engine/bus/port"

type Batch struct {
	Facts  []port.Fact
	Resync []Marker
	Next   int64
}
