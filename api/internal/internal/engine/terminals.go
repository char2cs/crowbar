package engine

import (
	"context"
	"log/slog"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

func RestoreTerminals(
	ctx context.Context,
	_ stack.Env,
	in stack.Layers,
) (
	out stack.Layers,
	shut stack.Closer,
	err error,
) {
	places := in.Repos.Folder.Access.Terminal
	present := func(
		ctx context.Context,
		owner domainterminal.Owner,
	) bool {
		if owner.ThreadID != "" {
			_, gone := places.ThreadPlace(ctx, owner.ThreadID)
			return gone == nil
		}
		_, gone := places.SpaceRoot(ctx, owner.SpaceID)
		return gone == nil
	}
	if err = in.Bench.Terminal.RestorePersisted(context.WithoutCancel(ctx), present); err != nil {
		slog.WarnContext(ctx, "daemon: restore persisted terminal sessions", "err", err)
	}
	return in, nil, nil
}
