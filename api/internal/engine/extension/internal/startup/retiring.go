package startup

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func Retiring(
	logger *slog.Logger,
	current func(held *registry.Record) (registry.Offer, error),
	retirer space.SettingRetirer,
) func(
	ctx context.Context,
	held *registry.Record,
	next registry.Offer,
) error {
	return func(
		ctx context.Context,
		held *registry.Record,
		next registry.Offer,
	) error {
		offer, err := current(held)
		if err != nil {
			logger.WarnContext(ctx, "extension: nothing to retire, old version unreadable", "extension", held.ID, "error", err)
			return nil
		}
		dropped, retyped := retired(offer.Entry.Contributions.Settings, next.Entry.Contributions.Settings)
		if err = retirer.Retire(ctx, held.ID, dropped, retyped); err != nil {
			return fmt.Errorf("extension: retire settings of %s: %w", held.ID, err)
		}
		return nil
	}
}

func retired(
	current []registry.Setting,
	next []registry.Setting,
) (
	dropped []setting.Key,
	retyped []setting.Key,
) {
	kinds := make(map[string]string, len(next))
	for _, declared := range next {
		kinds[declared.Key] = declared.Type
	}
	for _, declared := range current {
		kind, kept := kinds[declared.Key]
		if !kept {
			dropped = append(dropped, setting.Key(declared.Key))
			continue
		}
		if kind != declared.Type {
			retyped = append(retyped, setting.Key(declared.Key))
		}
	}
	return dropped, retyped
}
