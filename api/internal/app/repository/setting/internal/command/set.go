package command

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/setting/internal/store"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

func Set(
	ctx context.Context,
	settings store.Settings,
	value domainsetting.Value,
) error {
	fact, err := encodeChanged(value)
	if err != nil {
		return fmt.Errorf("repository/setting: set: %w", err)
	}
	if err := settings.Put(ctx, value, fact); err != nil {
		return fmt.Errorf("repository/setting: set: %w", err)
	}
	return nil
}
