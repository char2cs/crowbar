package files

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
)

type Source interface {
	scope.Gate
	read.Reader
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

func (s *source) Read(
	context.Context,
	string,
) (
	snap read.Snapshot,
	err error,
) {
	return read.Snapshot{}, nil
}
