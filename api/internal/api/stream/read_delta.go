package stream

import "github.com/char2cs/crowbar/api/internal/domain/event"

type ReadDelta struct {
	Source string
	Seq    int64
	Frame  event.Frame
}
