package lifecycle

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/extkit/install"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/subject"
)

func EnsureOn(
	ctx context.Context,
	s *session.Session,
	subj subject.Subject,
) error {
	if err := install.EnsureInstalled(ctx, s, subj); err != nil {
		return fmt.Errorf("ensure on %s: %w", subj.ID, err)
	}
	if err := s.Enable(ctx, subj.ID); err != nil {
		return fmt.Errorf("ensure on %s: %w", subj.ID, err)
	}
	return nil
}
