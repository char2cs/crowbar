package read

import "github.com/char2cs/crowbar/api/internal/domain/event"

type Delta struct {
	Source string
	Seq    int64
	Frame  event.Frame
}
