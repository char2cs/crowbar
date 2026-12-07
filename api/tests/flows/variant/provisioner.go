package variant

import "context"

type Provisioner interface {
	Open(ctx context.Context, job Job) (Session, error)
}
