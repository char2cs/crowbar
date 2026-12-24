package install

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
)

func Ensured(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
) error {
	return EnsureOn(ctx, s, subj)
}

func Removed(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
) error {
	if err := EnsureOn(ctx, s, subj); err != nil {
		return err
	}
	return Uninstalled(ctx, s, subj)
}

func Added(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
) error {
	_, err := Install(ctx, s, subj.Package)
	return err
}

func Disabled(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
) error {
	return s.Disable(ctx, subj.ID)
}

func Uninstalled(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
) error {
	if err := Disabled(ctx, s, subj); err != nil {
		return err
	}
	_, err := Uninstall(ctx, s, subj.ID)
	return err
}

func Updated(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
) error {
	_, err := Install(ctx, s, subj.Update)
	return err
}

func Migrated(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
) error {
	_, err := Install(ctx, s, subj.Migrate)
	return err
}

func RequireReinstallable(
	subj manifest.Subject,
) error {
	if subj.ID == BundledID {
		return fmt.Errorf("bundled %s: %w", subj.ID, ErrNotApplicable)
	}
	return nil
}
