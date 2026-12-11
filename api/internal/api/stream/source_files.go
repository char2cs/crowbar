package stream

import (
	"context"
	"fmt"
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
	scope Scope,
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
	snap ReadSnapshot,
	err error,
) {
	return ReadSnapshot{}, nil
}
