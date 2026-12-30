//go:build darwin && cgo

package backend

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/backend/fsevent"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

func New(
	ctx context.Context,
	spec stream.Spec,
) (
	be stream.Backend,
	err error,
) {
	if spec.Tree == "" {
		return newEntries(spec.Anchors)
	}
	if len(spec.Anchors) == 0 {
		return fsevent.New(ctx, spec)
	}
	names, err := newEntries(spec.Anchors)
	if err != nil {
		return nil, err
	}
	spec.Anchors = nil
	tree, err := fsevent.New(ctx, spec)
	if err != nil {
		return nil, Abort(err, names)
	}
	return merge(tree, names), nil
}
