package install

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
)

func EnsureOn(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
) error {
	if err := EnsureInstalled(ctx, s, subj); err != nil {
		return fmt.Errorf("ensure on %s: %w", subj.ID, err)
	}
	if err := s.Enable(ctx, subj.ID); err != nil {
		return fmt.Errorf("ensure on %s: %w", subj.ID, err)
	}
	return nil
}
