package faults

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/extkit/session"
)

func Trigger(
	ctx context.Context,
	s *session.Session,
	fault string,
) (
	value string,
	err error,
) {
	if value, err = s.Act(ctx, FaultyExtension, session.Action{ID: fault, Origin: session.OriginUser}); err != nil {
		return "", fmt.Errorf("trigger %s: %w", fault, err)
	}
	return value, nil
}
