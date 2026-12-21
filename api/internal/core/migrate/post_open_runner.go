package migrate

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/session"
)

type PostOpenRunner interface {
	RunPostOpen(ctx context.Context, impls apply.Impls) error
}

var _ PostOpenRunner = (*session.Session)(nil)
