package contract

import (
	"context"
	"fmt"
)

const (
	entrySlot = "entry:"
	blobSlot  = "blob:"
)

func (s *Storage) remember(
	ctx context.Context,
	key string,
) (
	prior []byte,
	err error,
) {
	entry, found, err := s.ports.Entries.Get(ctx, s.owner, key)
	if err != nil {
		return nil, fmt.Errorf("storage: read %s: %w", key, err)
	}
	journal, inside := journalFor(ctx, s.owner)
	if !inside || journal.has(entrySlot+key) {
		return entry.Value, nil
	}
	journal.note(entrySlot+key, func(undo context.Context) error {
		if !found {
			return s.ports.Writes.Delete(undo, s.owner, key, nil)
		}
		_, restoreErr := s.ports.Writes.Set(undo, s.owner, key, entry.Value, nil)
		return restoreErr
	})
	return entry.Value, nil
}

func (s *Storage) rememberBlob(
	ctx context.Context,
	key string,
) (
	prior []byte,
	err error,
) {
	data, found, err := s.ports.Blobs.GetBlob(ctx, s.owner, key)
	if err != nil {
		return nil, fmt.Errorf("storage: read blob %s: %w", key, err)
	}
	journal, inside := journalFor(ctx, s.owner)
	if !inside || journal.has(blobSlot+key) {
		return data, nil
	}
	journal.note(blobSlot+key, func(undo context.Context) error {
		if !found {
			return s.ports.Puts.DeleteBlob(undo, s.owner, key)
		}
		return s.ports.Puts.PutBlob(undo, s.owner, key, data)
	})
	return data, nil
}
