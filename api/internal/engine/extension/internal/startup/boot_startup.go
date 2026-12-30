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

var errInstalledByAnother = errors.New("an extension somebody installed under this id is kept; uninstall it to get the one that comes with Crowbar at the next start")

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
	failures := make([]error, 0, len(held)+len(s.ports.Bundled))
	for _, installed := range held {
		failures = append(failures, s.release(ctx, installed))
	}
	for _, member := range s.ports.Bundled {
		failures = append(failures, s.seed(ctx, member, held))
	}
	return errors.Join(failures...)
}

func (s *bootStartup) release(
	ctx context.Context,
	installed *registry.Record,
) error {
	listed := len(s.ports.Bundled) == 0 || s.ports.Bundled.Holds(installed.ID)
	if listed || !installed.Bundled {
		return nil
	}
	return s.written(ctx, installed.ID, s.ports.Marking.ReleaseBundled)
}

func (s *bootStartup) seed(
	ctx context.Context,
	member bundle.Entry,
	held []*registry.Record,
) error {
	if theirs(member, held) {
		s.report(ctx, member.ID, notSeeded, errInstalledByAnother)
		return nil
	}
	err := seed.Seed(ctx, s.ports.Installer(member.ID), s.ports.Enroller, member)
	if err != nil {
		s.unseeded(ctx, member.ID, err)
	}
	return s.written(ctx, member.ID, s.ports.Marking.MarkBundled)
}

func theirs(
	member bundle.Entry,
	held []*registry.Record,
) bool {
	if member.OnAtStart {
		return false
	}
	return slices.ContainsFunc(held, func(
		installed *registry.Record,
	) bool {
		ours := installed.Bundled || installed.WasBundled
		return installed.ID == member.ID && installed.Current.Version != "" && !ours
	})
}

func (s *bootStartup) unseeded(
	ctx context.Context,
	id extension.ID,
	cause error,
) {
	s.report(ctx, id, notSeeded, cause)
	if marked := s.ports.Failing.Fail(ctx, id, cause.Error()); marked != nil {
		s.ports.Logger.ErrorContext(ctx, "extension: failure not recorded", "extension", id, "error", marked)
	}
}

func (s *bootStartup) written(
	ctx context.Context,
	id extension.ID,
	write func(ctx context.Context, id extension.ID) error,
) error {
	err := write(ctx, id)
	if err == nil {
		return nil
	}
	if !archive.WriteFailed(err) {
		return fmt.Errorf("boot: record whether %s comes with Crowbar: %w", id, err)
	}
	s.ports.Logger.ErrorContext(ctx, "extension: not recorded whether it comes with Crowbar", "extension", id, "error", err)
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
