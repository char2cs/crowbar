package extension

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const retireFailure = "extension: retire settings of %s: %w"

func (e *engine) retire(
	ctx context.Context,
	held *registry.Record,
	next registry.Offer,
) error {
	current := unpack.Result{ID: held.ID, Version: held.Current.Version.String(), Digest: held.Current.Digest}
	offer, _, _, err := e.offerOf(current)
	if err != nil {
		return fmt.Errorf(retireFailure, held.ID, err)
	}
	dropped, retyped := retired(offer.Entry.Contributions.Settings, next.Entry.Contributions.Settings)
	if err = e.retirer.Retire(ctx, held.ID, dropped, retyped); err != nil {
		return fmt.Errorf(retireFailure, held.ID, err)
	}
	return nil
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
