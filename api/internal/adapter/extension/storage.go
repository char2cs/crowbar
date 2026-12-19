package extension

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Storage struct {
	entries purger
	blobs   purger
}

func NewStorage(
	entries purger,
	blobs purger,
) *Storage {
	return &Storage{entries: entries, blobs: blobs}
}

func (s *Storage) Purge(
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
