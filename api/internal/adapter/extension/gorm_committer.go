package extension

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/extension/blob"
	"github.com/char2cs/crowbar/api/internal/adapter/extension/entry"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/storage/changeset"
)

type gormCommitter struct {
	blobs   blob.Store
	handoff func(owner extension.ID) any
}

func NewCommitter(
	blobs blob.Store,
	handoff func(owner extension.ID) any,
) Committer {
	return &gormCommitter{blobs: blobs, handoff: handoff}
}

func (c *gormCommitter) Check(
	key string,
	data []byte,
) error {
	return c.blobs.Check(key, data)
}

func (c *gormCommitter) Commit(
	ctx context.Context,
	owner extension.ID,
	changes changeset.Changes,
	transaction func(write func(native any) error) error,
) error {
	return c.blobs.Replace(ctx, owner, changes.Blobs, func(blobs func(tx *gorm.DB) error) error {
		return transaction(c.within(ctx, owner, changes.Entries, blobs))
	})
}

func (c *gormCommitter) within(
	ctx context.Context,
	owner extension.ID,
	entries []changeset.Entry,
	blobs func(tx *gorm.DB) error,
) func(native any) error {
	return func(
		native any,
	) error {
		tx, ok := native.(*gorm.DB)
		if !ok {
			return fmt.Errorf("extension commit: transaction is %T, not *gorm.DB", native)
		}
		return c.write(tx.WithContext(ctx), owner, entries, blobs)
	}
}

func (c *gormCommitter) write(
	tx *gorm.DB,
	owner extension.ID,
	entries []changeset.Entry,
	blobs func(tx *gorm.DB) error,
) error {
	if err := entry.Apply(tx, owner, entries); err != nil {
		return err
	}
	if err := blobs(tx); err != nil {
		return err
	}
	if err := tx.Delete(c.handoff(owner)).Error; err != nil {
		return fmt.Errorf("extension commit: drop handoff of %s: %w", owner, err)
	}
	return nil
}
