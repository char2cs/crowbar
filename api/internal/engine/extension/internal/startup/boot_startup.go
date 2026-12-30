package startup

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/extension/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/archive"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/incoming"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/seed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	unreadable = "extension cannot be read: "
	notLive    = "extension cannot be turned on: "
	notSeeded  = "extension cannot be set up: "
	notUpdated = "extension cannot be updated: "
)

type bootStartup struct {
	ports  Ports
	failed map[extension.ID]string
}

func New(
	ports Ports,
) Startup {
	return &bootStartup{ports: ports, failed: map[extension.ID]string{}}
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
	held, err := s.ports.Records.List(ctx)
	if err != nil {
		return fmt.Errorf("boot: list installed: %w", err)
	}
	failures := make([]error, 0, len(s.ports.Bundled))
	for _, member := range s.ports.Bundled {
		failures = append(failures, s.seed(ctx, member, held))
	}
	return errors.Join(failures...)
}

func (s *bootStartup) seed(
	ctx context.Context,
	member bundle.Entry,
	held []*registry.Record,
) error {
	err := seed.Seed(ctx, s.ports.Installer(member.ID), s.ports.Enroller, member)
	if err == nil {
		return s.mark(ctx, member.ID)
	}
	s.report(ctx, member.ID, notSeeded, err)
	if marked := s.ports.Failing.Fail(ctx, member.ID, err.Error()); marked != nil {
		s.ports.Logger.ErrorContext(ctx, "extension: failure not recorded", "extension", member.ID, "error", marked)
	}
	installed := slices.ContainsFunc(held, func(
		record *registry.Record,
	) bool {
		return record.ID == member.ID && record.Current.Version != ""
	})
	if installed && !member.OnAtStart {
		return nil
	}
	return s.mark(ctx, member.ID)
}

func (s *bootStartup) mark(
	ctx context.Context,
	id extension.ID,
) error {
	err := s.ports.Marking.MarkBundled(ctx, id)
	if err == nil {
		return nil
	}
	if !archive.WriteFailed(err) {
		return fmt.Errorf("boot: mark %s as coming with Crowbar: %w", id, err)
	}
	s.ports.Logger.ErrorContext(ctx, "extension: not marked as coming with Crowbar", "extension", id, "error", err)
	return nil
}

func (s *bootStartup) Contain(
	ctx context.Context,
	held *registry.Record,
	failure error,
) error {
	if failure == nil || !held.Bundled {
		return failure
	}
	s.report(ctx, held.ID, notUpdated, failure)
	return nil
}

func (s *bootStartup) report(
	ctx context.Context,
	id extension.ID,
	what string,
	cause error,
) {
	s.ports.Logger.ErrorContext(ctx, "extension: failed at start", "extension", id, "error", cause)
	s.failed[id] = what + cause.Error()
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
	for id, reason := range s.failed {
		s.ports.Records.Explain(id, reason)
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
