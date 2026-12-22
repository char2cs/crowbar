package doc

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
)

type source struct {
	admitter Admitter
}

func New(
	admitter Admitter,
) subscription.Gate {
	return &source{admitter: admitter}
}

func (s *source) Admit(
	ctx context.Context,
	scope subscription.Scope,
) (
	err error,
) {
	if err := s.admitter.Admit(ctx, scope.Key); err != nil {
		return fmt.Errorf("stream: doc %s: %w", scope.Key, err)
	}
	return nil
}
