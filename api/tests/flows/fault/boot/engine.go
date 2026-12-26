package boot

import "context"

type Engine interface {
	PID() int
	WaitHealthy(ctx context.Context) error
	Stop(ctx context.Context) error
}
