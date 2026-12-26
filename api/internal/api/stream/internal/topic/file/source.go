package file

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
)

type Source struct {
	locator Locator
}

func New(
	locator Locator,
) *Source {
	return &Source{locator: locator}
}

func (s *Source) Admit(
	ctx context.Context,
	scope subscription.Scope,
) (
	err error,
) {
	if _, err := s.locator.Locate(ctx, scope.Key); err != nil {
		return fmt.Errorf("stream: files %s: %w", scope.Key, err)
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
