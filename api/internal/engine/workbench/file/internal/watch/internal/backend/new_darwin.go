//go:build darwin && cgo

package backend

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/backend/internal/fsevents"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

func New(
	ctx context.Context,
	spec stream.Spec,
) (
	be stream.Backend,
	err error,
) {
	return fsevents.New(ctx, spec)
}
