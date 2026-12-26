package harness

import "context"

type Flow struct {
	Caller    Caller
	Clock     Clock
	Targets   Targets
	Reconnect func(ctx context.Context) error
}
