package files

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
)

type Source interface {
	scope.Gate
}

type source struct {
	roots Roots
}

func New(
	roots Roots,
) Source {
	return &source{roots: roots}
}

func (s *source) Admit(
	ctx context.Context,
	scope scope.Scope,
) (
	err error,
) {
	if _, err := s.roots.Root(ctx, scope.Key); err != nil {
		return fmt.Errorf("stream: files %s: %w", scope.Key, err)
	}
	return nil
}
