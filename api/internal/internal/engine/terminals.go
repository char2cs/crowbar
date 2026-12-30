package engine

import (
	"context"
	"log/slog"

	domainplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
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
	absent := OwnerIsAbsent(places.ThreadPlace, places.SpaceRoot, places.RowSpace)
	if err = in.Bench.Terminal.RestorePersisted(context.WithoutCancel(ctx), absent); err != nil {
		slog.WarnContext(ctx, "daemon: restore persisted terminal sessions", "err", err)
	}
	return in, nil, nil
}

func OwnerIsAbsent(
	threadPlace func(context.Context, string) (domainplace.Terminal, error),
	spaceRoot func(context.Context, string) (string, error),
	rowSpace func(context.Context, string) (string, error),
) func(context.Context, domainterminal.Owner) bool {
	return func(
		ctx context.Context,
		owner domainterminal.Owner,
	) bool {
		err := lookUp(ctx, owner, threadPlace, spaceRoot, rowSpace)
		if err == nil {
			return false
		}
		if problem.CodeOf(err) == problem.NotFound {
			return true
		}
		slog.WarnContext(ctx, "daemon: restore terminal: owner not readable, kept", "owner", owner.Key(), "err", err)
		return false
	}
}

func lookUp(
	ctx context.Context,
	owner domainterminal.Owner,
	threadPlace func(context.Context, string) (domainplace.Terminal, error),
	spaceRoot func(context.Context, string) (string, error),
	rowSpace func(context.Context, string) (string, error),
) (
	err error,
) {
	if owner.ThreadID != "" {
		_, err = threadPlace(ctx, owner.ThreadID)
		return err
	}
	if owner.FolderID != "" {
		_, err = rowSpace(ctx, owner.FolderID)
		return err
	}
	_, err = spaceRoot(ctx, owner.SpaceID)
	return err
}
