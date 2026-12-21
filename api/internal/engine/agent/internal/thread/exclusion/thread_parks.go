package exclusion

import "context"

type threadParks struct {
	cancels  map[*context.CancelCauseFunc]struct{}
	stopping int
	stopped  chan struct{}
}
