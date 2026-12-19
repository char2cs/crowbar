package reconcile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type ThreadPlacement interface {
	Drop(
		ctx context.Context,
		space string,
		thread thread.ID,
		working threadview.Working,
	) error
}
