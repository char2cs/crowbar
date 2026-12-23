package startup

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/incoming"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/seed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	unreadable = "extension cannot be read: "
	notLive    = "extension cannot be turned on: "
)

type Startup interface {
	Sweep(
		ctx context.Context,
	)

	SeedBundled(
		ctx context.Context,
	) error

	Revive(
		ctx context.Context,
		blamed []extension.ID,
		halted bool,
	) error
}

type startup struct {
	ports Ports
}

func New(
	ports Ports,
) Startup {
	return &startup{ports: ports}
}

func (s *startup) Sweep(
	ctx context.Context,
) {
	swept := errors.Join(
		s.ports.Leftovers.Recover(),
		incoming.New(s.ports.Home, s.ports.Logger).Sweep(),
	)
	if swept != nil {
		s.ports.Logger.WarnContext(ctx, "extension: leftovers not removed", "error", swept)
	}
}

func (s *startup) SeedBundled(
	ctx context.Context,
) error {
	err := seed.Seed(ctx, s.ports.Installer, s.ports.Enroller, s.ports.Bundled)
	if err == nil {
		return nil
	}
	s.ports.Logger.ErrorContext(ctx, "bundled git not installed", "error", err)
	marked := s.ports.Failing.Fail(ctx, bundle.GitID, err.Error())
	return errors.Join(fmt.Errorf("boot: %w", err), marked)
}

func (s *startup) Revive(
	ctx context.Context,
	blamed []extension.ID,
	halted bool,
) error {
	records, err := s.ports.Records.List(ctx)
	if err != nil {
		return fmt.Errorf("boot: list installed: %w", err)
	}
	for _, held := range records {
		s.revive(ctx, held, !halted && !slices.Contains(blamed, held.ID))
	}
	return nil
}

func (s *startup) revive(
	ctx context.Context,
	held *registry.Record,
	allowed bool,
) {
	if held.Current.Version == "" {
		return
	}
	if err := s.ports.Declare(ctx, held.ID); err != nil {
		s.explain(ctx, held.ID, unreadable, err)
		return
	}
	if !allowed || !held.Live() {
		return
	}
	if err := s.ports.Live(ctx, held.ID); err != nil {
		s.explain(ctx, held.ID, notLive, err)
	}
}

func (s *startup) explain(
	ctx context.Context,
	id extension.ID,
	what string,
	cause error,
) {
	s.ports.Logger.ErrorContext(ctx, "extension: not loaded at start", "extension", id, "error", cause)
	s.ports.Records.Explain(id, what+cause.Error())
}
