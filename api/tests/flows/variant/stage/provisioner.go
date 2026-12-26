package stage

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

type Provisioner interface {
	Open(ctx context.Context, job verdict.Job) (Session, error)
}
