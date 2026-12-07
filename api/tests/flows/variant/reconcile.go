package variant

import "context"

type Reconcile func(ctx context.Context, whenErr error) error
