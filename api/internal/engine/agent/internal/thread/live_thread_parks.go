package thread

import "context"

type liveThreadParks struct {
	cancels  map[*context.CancelCauseFunc]struct{}
	stopping int
	stopped  chan struct{}
}
