package stream

import (
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type ReadDelta struct {
	Source string
	Seq    int64
	Frame  wire.Frame
}
