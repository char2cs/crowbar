package observe

import (
	"context"
)

type Panes interface {
	Query(ctx context.Context, label string) (string, error)
	Eval(ctx context.Context, label string, script string) (string, error)
}
