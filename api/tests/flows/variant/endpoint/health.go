package endpoint

import "context"

type Health interface {
	WaitHealthy(ctx context.Context) error
}
