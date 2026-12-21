package report

import (
	"context"
)

type Sink interface {
	Report(ctx context.Context, err error)
}
