package snapshot

import "context"

type feedWriter struct {
	out  chan<- Frame
	last int64
}

func (w *feedWriter) emit(
	ctx context.Context,
	frame Frame,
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
