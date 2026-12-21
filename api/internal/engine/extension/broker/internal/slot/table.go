package slot

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Table interface {
	Acquire(ctx context.Context, owner extension.ID, lane Lane) (err error)
	Release(owner extension.ID)
}
