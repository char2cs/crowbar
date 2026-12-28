package supervisor

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Runner interface {
	Run(ctx context.Context, id extension.ID, invoke func(ctx context.Context) ([]any, error)) (results []any, err error)
	RunPulled(ctx context.Context, id extension.ID, invoke func(ctx context.Context) ([]any, error)) (results []any, err error)
	Job(name string) func(ctx context.Context, id extension.ID, invoke func(ctx context.Context) ([]any, error)) (results []any, err error)
	Restart(id extension.ID)
	Denied(id extension.ID)
}
