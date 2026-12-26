package command

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/setting/internal/store"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

func Delete(
	ctx context.Context,
	settings store.Settings,
	key domainsetting.Key,
) error {
	if err := settings.Remove(ctx, key); err != nil {
		return fmt.Errorf("repository/setting: delete: %w", err)
	}
	return nil
}
