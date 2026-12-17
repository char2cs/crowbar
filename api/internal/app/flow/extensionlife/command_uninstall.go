package extensionlife

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
)

const uninstallFailure = "extensionlife: uninstall %s: %w"

func (l *Extensionlife) Uninstall(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	if err := l.packages.BeginRemoval(ctx, id); err != nil {
		return fmt.Errorf(uninstallFailure, id, err)
	}
	cleaned := errors.Join(
		wrapUninstall(id, l.detachFolders(ctx, id)),
		wrapUninstall(id, l.deleteSettings(ctx, id)),
		wrapUninstall(id, l.storage.Purge(ctx, id)),
		wrapUninstall(id, l.secrets.Purge(ctx, id)),
	)
	if cleaned != nil {
		return cleaned
	}
	return wrapUninstall(id, l.packages.Remove(ctx, id))
}

func wrapUninstall(
	id domain.ExtensionID,
	err error,
) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf(uninstallFailure, id, err)
}
