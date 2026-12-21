package timer

import "context"

type Runner interface {
	Run(ctx context.Context)
}
