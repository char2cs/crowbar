package variant

import "context"

type Executor interface {
	Execute(ctx context.Context, job Job) error
}
