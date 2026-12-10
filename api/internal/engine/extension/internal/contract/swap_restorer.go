package contract

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type SwapRestorer struct {
	versions SwapVersions
	records  SwapRecords
}

func NewSwapRestorer(
	versions SwapVersions,
	records SwapRecords,
) *SwapRestorer {
	return &SwapRestorer{versions: versions, records: records}
}

func (r *SwapRestorer) Restore(
	ctx context.Context,
	extension domain.ExtensionID,
) (
	restored bool,
	err error,
) {
	err = r.versions.Rollback(extension)
	if errors.Is(err, model.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("contract: restore %s: versions: %w", extension, err)
	}
	if err = r.records.Rollback(ctx, extension); err != nil {
		return false, fmt.Errorf("contract: restore %s: records: %w", extension, err)
	}
	return true, nil
}
