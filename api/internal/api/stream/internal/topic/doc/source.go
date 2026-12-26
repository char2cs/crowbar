package doc

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
)

type source struct {
	admitter Admitter
}

func New(
	admitter Admitter,
) Reader {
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

func (s *source) Read(
	context.Context,
	string,
) (
	snap topic.Snapshot,
	err error,
) {
	return topic.Snapshot{}, nil
}
