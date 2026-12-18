package doc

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
	admitter Admitter
}

func New(
	admitter Admitter,
) Source {
	return &source{admitter: admitter}
}

func (s *source) Admit(
	ctx context.Context,
	scope scope.Scope,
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
	snap read.Snapshot,
	err error,
) {
	return read.Snapshot{}, nil
}
