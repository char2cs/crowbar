//go:build !darwin

package backend

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/backend/internal/notify"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

func New(
	ctx context.Context,
	spec stream.Spec,
) (
	be stream.Backend,
	err error,
) {
	if spec.File {
		return notify.NewFile(spec.Tree)
	}
	return notify.NewTree(ctx, spec)
}
