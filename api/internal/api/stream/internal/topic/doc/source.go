package doc

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
)

type Source struct {
	admitter Admitter
}

func New(
	admitter Admitter,
) *Source {
	return &Source{admitter: admitter}
}

func (s *Source) Admit(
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

func (s *Source) Read(
	context.Context,
	string,
) (
	snap topic.Snapshot,
	err error,
) {
	return topic.Snapshot{}, nil
}
