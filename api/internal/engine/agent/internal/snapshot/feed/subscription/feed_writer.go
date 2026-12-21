package subscription

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/frame"
)

type feedWriter struct {
	out  chan<- frame.Frame
	last int64
}

func (w *feedWriter) emit(
	ctx context.Context,
	frame frame.Frame,
) bool {
	select {
	case w.out <- frame:
		if frame.Row != nil {
			w.last = frame.Row.Seq
		}
		return true
	case <-ctx.Done():
		return false
	}
}
