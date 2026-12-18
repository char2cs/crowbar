package doc

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
)

type SourceDoc struct {
	admitter SourceDocAdmitter
}

func NewSourceDoc(
	admitter SourceDocAdmitter,
) *SourceDoc {
	return &SourceDoc{admitter: admitter}
}

func (s *SourceDoc) Admit(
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

func (s *SourceDoc) Read(
	context.Context,
	string,
) (
	snap read.ReadSnapshot,
	err error,
) {
	return read.ReadSnapshot{}, nil
}
