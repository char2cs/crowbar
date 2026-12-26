package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
)

type Creator interface {
	Create(
		ctx context.Context,
		owner extension.ID,
		spec threadview.ThreadSpec,
	) (
		thread.ID,
		error,
	)
}
