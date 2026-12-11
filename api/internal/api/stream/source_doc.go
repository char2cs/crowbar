package stream

import (
	"context"
	"fmt"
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
	scope Scope,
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
	snap ReadSnapshot,
	err error,
) {
	return ReadSnapshot{}, nil
}
