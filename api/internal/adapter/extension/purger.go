package extension

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type purger struct {
	entries Storage
	blobs   Storage
}

func NewStorage(
	entries Storage,
	blobs Storage,
) Storage {
	return &purger{entries: entries, blobs: blobs}
}

func (s *purger) Purge(
	ctx context.Context,
	id extension.ID,
) error {
	if err := s.entries.Purge(ctx, id); err != nil {
		return fmt.Errorf("extension storage: purge %s: %w", id, err)
	}
	if err := s.blobs.Purge(ctx, id); err != nil {
		return fmt.Errorf("extension storage: purge %s: %w", id, err)
	}
	return nil
}
