package extension

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func (e *Extension) recoverUpdates(
	ctx context.Context,
) error {
	ids, err := e.unpacker.Installed()
	if err != nil {
		return err
	}
	failures := make([]error, 0, len(ids))
	for _, id := range ids {
		failures = append(failures, e.recoverUpdate(ctx, id))
	}
	return errors.Join(failures...)
}

func (e *Extension) recoverUpdate(
	ctx context.Context,
	id extension.ID,
) error {
	held, err := e.registry.Find(ctx, id)
	if err != nil {
		return err
	}
	if !hasStagedUpdate(held) {
		return nil
	}
	current, err := e.unpacker.Current(id)
	if err != nil || current != held.Staged.Version.String() {
		return err
	}
	return e.finish(ctx, bundle.Unpacked{ID: id, Version: current, Digest: held.Staged.Digest})
}

func hasStagedUpdate(
	held *registry.Record,
) bool {
	return held != nil && held.Staged != nil
}
