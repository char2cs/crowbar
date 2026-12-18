package files

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
)

type SourceFiles struct {
	roots SourceFilesRoots
}

func NewSourceFiles(
	roots SourceFilesRoots,
) *SourceFiles {
	return &SourceFiles{roots: roots}
}

func (s *SourceFiles) Admit(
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

func (s *SourceFiles) Read(
	context.Context,
	string,
) (
	snap read.ReadSnapshot,
	err error,
) {
	return read.ReadSnapshot{}, nil
}
