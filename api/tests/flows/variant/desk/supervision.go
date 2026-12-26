package desk

import "context"

type Supervision interface {
	Settled(ctx context.Context) error
}
