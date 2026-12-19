package birth

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/entry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/env"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/palette"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/profile"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/spec"
)

func (b *Birth) birthTheme(
	ctx context.Context,
) spec.Option {
	stored, ok, err := b.themes.Get(ctx)
	if err != nil {
		slog.Warn("terminal: host theme unavailable at birth", "err", err)
	}
	if !ok {
		return spec.WithTheme(nil, nil)
	}
	return spec.WithTheme(palette.ParseHex(stored.Background), palette.ParseHex(stored.Foreground))
}

func (b *Birth) respawnShell(
	ctx context.Context,
	ent *entry.Entry,
	cwd string,
	notice []byte,
) (
	s *session.Session,
	err error,
) {
	s, err = session.NewRestored(
		b.renderer, ent.ID, ent.Shell, cwd, ent.ProfileID, env.Pty(), ent.Blob, b.birthTheme(ctx),
	)
	if err != nil {
		return nil, err
	}
	if len(notice) > 0 {
		s.InjectLocal(notice)
	}
	return s, nil
}

func (b *Birth) profileFor(
	ctx context.Context,
	profileID string,
) (
	profile.Profile,
	error,
) {
	if profileID == "" {
		return profile.Profile{}, nil
	}
	row, ok, err := b.profiles.Get(ctx, profileID)
	if err != nil {
		return profile.Profile{}, err
	}
	if !ok {
		return profile.Profile{}, fmt.Errorf("%w: %s", catalog.ErrNotFound, profileID)
	}
	return profile.Profile{
		Shell:            row.Shell,
		StartupDirectory: row.StartupDirectory,
		StartupCommands:  row.StartupCommands,
	}, nil
}
