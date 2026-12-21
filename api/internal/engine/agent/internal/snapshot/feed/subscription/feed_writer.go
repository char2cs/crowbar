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
	out frame.Frame,
) bool {
	select {
	case w.out <- out:
		if out.Row != nil {
			w.last = out.Row.Seq
		}
		return true
	case <-ctx.Done():
		return false
	}
}
