package observe

import (
	"context"
)

type Panes interface {
	Query(ctx context.Context, label string) (string, error)
	Eval(ctx context.Context, label, script string) (string, error)
}
