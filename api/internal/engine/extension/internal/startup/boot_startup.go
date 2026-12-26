package startup

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/archive"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/incoming"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/seed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	unreadable = "extension cannot be read: "
	notLive    = "extension cannot be turned on: "
)

type bootStartup struct {
	ports Ports
}

func New(
	ports Ports,
) Startup {
	return &bootStartup{ports: ports}
}

func (s *bootStartup) Sweep(
	ctx context.Context,
) {
	swept := errors.Join(
		s.ports.Leftovers.Recover(),
		incoming.New(s.ports.Home).Sweep(),
	)
	if swept != nil {
		s.ports.Logger.WarnContext(ctx, "extension: leftovers not removed", "error", swept)
	}
}

func (s *bootStartup) SeedBundled(
	ctx context.Context,
) error {
	err := seed.Seed(ctx, s.ports.Installer, s, s.ports.Bundled)
	if err == nil {
		return nil
	}
	s.ports.Logger.ErrorContext(ctx, "bundled git not installed", "error", err)
	marked := s.ports.Failing.Fail(ctx, bundle.GitID, err.Error())
	if !s.mayStartWithout(ctx, err) {
		return errors.Join(fmt.Errorf("boot: %w", err), marked)
	}
	if marked != nil {
		s.ports.Logger.ErrorContext(ctx, "bundled git failure not recorded", "error", marked)
	}
	return nil
}

func (s *bootStartup) Enroll(
	ctx context.Context,
	unpacked unpack.Result,
) error {
	records, err := s.ports.Records.List(ctx)
	if err != nil {
		return fmt.Errorf("boot: list installed: %w", err)
	}
	recorded := slices.ContainsFunc(records, func(held *registry.Record) bool {
		current := held.Current
		return held.ID == unpacked.ID && string(current.Version) == unpacked.Version && current.Digest == unpacked.Digest
	})
	if recorded {
		return nil
	}
	return s.ports.Enroller.Enroll(ctx, unpacked)
}

func (s *bootStartup) mayStartWithout(
	ctx context.Context,
	failure error,
) bool {
	if !archive.WriteFailed(failure) {
		return false
	}
	return !errors.Is(failure, seed.ErrEnroll) || !s.gitInstalled(ctx)
}

func (s *bootStartup) gitInstalled(
	ctx context.Context,
) bool {
	records, err := s.ports.Records.List(ctx)
	if err != nil {
		s.ports.Logger.ErrorContext(ctx, "bundled git record not read", "error", err)
		return true
	}
	return slices.ContainsFunc(records, func(held *registry.Record) bool {
		return held.ID == bundle.GitID && held.Current.Version != ""
	})
}

func (s *bootStartup) Revive(
	ctx context.Context,
	blamed []extension.ID,
) error {
	return s.each(ctx, func(held *registry.Record) {
		kept := !slices.Contains(blamed, held.ID) && held.Live()
		if !s.declared(ctx, held) || !kept {
			return
		}
		if err := s.ports.Live(ctx, held.ID); err != nil {
			s.explain(ctx, held.ID, notLive, err)
		}
	})
}

func (s *bootStartup) Load(
	ctx context.Context,
) error {
	return s.each(ctx, func(held *registry.Record) {
		s.declared(ctx, held)
	})
}

func (s *bootStartup) each(
	ctx context.Context,
	visit func(held *registry.Record),
) error {
	records, err := s.ports.Records.List(ctx)
	if err != nil {
		return fmt.Errorf("boot: list installed: %w", err)
	}
	for _, held := range records {
		if held.Current.Version != "" {
			visit(held)
		}
	}
	return nil
}

func (s *bootStartup) declared(
	ctx context.Context,
	held *registry.Record,
) bool {
	err := s.ports.Declare(ctx, held.ID)
	if err != nil {
		s.explain(ctx, held.ID, unreadable, err)
	}
	return err == nil
}

func (s *bootStartup) explain(
	ctx context.Context,
	id extension.ID,
	what string,
	cause error,
) {
	s.ports.Logger.ErrorContext(ctx, "extension: not loaded at start", "extension", id, "error", cause)
	s.ports.Records.Explain(id, what+cause.Error())
}

func Retiring(
	logger *slog.Logger,
	current func(held *registry.Record) (registry.Offer, error),
	retire func(
		ctx context.Context,
		held *registry.Record,
		next registry.Offer,
	) error,
) func(
	ctx context.Context,
	held *registry.Record,
	next registry.Offer,
) error {
	return func(
		ctx context.Context,
		held *registry.Record,
		next registry.Offer,
	) error {
		if _, err := current(held); err != nil {
			logger.WarnContext(ctx, "extension: nothing to retire, old version unreadable", "extension", held.ID, "error", err)
			return nil
		}
		return retire(ctx, held, next)
	}
}
