package lifecycle

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/extkit/install"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/subject"
)

func Ensured(
	ctx context.Context,
	s *session.Session,
	subj subject.Subject,
) error {
	return EnsureOn(ctx, s, subj)
}

func Removed(
	ctx context.Context,
	s *session.Session,
	subj subject.Subject,
) error {
	if err := EnsureOn(ctx, s, subj); err != nil {
		return err
	}
	_, err := install.Uninstall(ctx, s, subj.ID)
	return err
}

func Installed(
	ctx context.Context,
	s *session.Session,
	subj subject.Subject,
) error {
	_, err := install.Install(ctx, s, subj.Package)
	return err
}

func Disabled(
	ctx context.Context,
	s *session.Session,
	subj subject.Subject,
) error {
	return s.Disable(ctx, subj.ID)
}

func Uninstalled(
	ctx context.Context,
	s *session.Session,
	subj subject.Subject,
) error {
	_, err := install.Uninstall(ctx, s, subj.ID)
	return err
}

func Updated(
	ctx context.Context,
	s *session.Session,
	subj subject.Subject,
) error {
	_, err := install.Install(ctx, s, subj.Update)
	return err
}

func Migrated(
	ctx context.Context,
	s *session.Session,
	subj subject.Subject,
) error {
	_, err := install.Install(ctx, s, subj.Migrate)
	return err
}

func RequireReinstallable(
	subj subject.Subject,
) error {
	if subj.ID == install.BundledID {
		return fmt.Errorf("bundled %s: %w", subj.ID, install.ErrNotApplicable)
	}
	return nil
}
