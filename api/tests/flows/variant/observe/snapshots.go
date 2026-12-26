package observe

import (
	"context"
)

type Snapshots interface {
	Snapshot(ctx context.Context) ([]Element, error)
}
