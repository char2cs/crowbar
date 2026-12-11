package extensionlife

import (
	"context"
	"errors"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

func (l *Extensionlife) deleteSettings(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	values, err := l.settings.ListByPrefix(ctx, id)
	if err != nil {
		return err
	}
	var failures []error
	for _, key := range ownedKeys(values, id) {
		failures = append(failures, l.settings.Delete(ctx, key))
	}
	return errors.Join(failures...)
}

func ownedKeys(
	values []domainsetting.Value,
	id domain.ExtensionID,
) (
	keys []domainsetting.Key,
) {
	for _, value := range values {
		if value.Key.OwnedBy(id) {
			keys = append(keys, value.Key)
		}
	}
	slices.Sort(keys)
	return slices.Compact(keys)
}
