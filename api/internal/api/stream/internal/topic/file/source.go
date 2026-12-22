package file

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
)

type Source struct {
	roots Roots
}

func New(
	roots Roots,
) *Source {
	return &Source{roots: roots}
}

func (s *Source) Admit(
	ctx context.Context,
	scope subscription.Scope,
) (
	err error,
) {
	if _, err := s.roots.Root(ctx, scope.Key); err != nil {
		return fmt.Errorf("stream: files %s: %w", scope.Key, err)
	}
	return nil
}
