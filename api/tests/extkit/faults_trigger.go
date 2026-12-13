package extkit

import (
	"context"
	"fmt"
)

func (s *HarnessSession) Trigger(
	ctx context.Context,
	fault string,
) (
	value string,
	err error,
) {
	if value, err = s.Act(ctx, FaultyExtension, HarnessAction{ID: fault, Origin: OriginUser}); err != nil {
		return "", fmt.Errorf("trigger %s: %w", fault, err)
	}
	return value, nil
}
