package topic

import (
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type Delta struct {
	Source string
	Seq    int64
	Frame  wire.Frame
}
