package observe

import (
	"context"
	"errors"
)

var ErrNoPane = errors.New("shell: no pane in the shown tab answered")

type Panes interface {
	Query(ctx context.Context, label string) (string, error)
	Eval(ctx context.Context, label, script string) (string, error)
}
