package extensionlife

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func (l *Extensionlife) Install(
	ctx context.Context,
	path string,
) (
	installed *registry.Record,
	err error,
) {
	installed, err = l.packages.Install(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("extensionlife: install %s: %w", path, err)
	}
	if err = l.cancel.Cancel(ctx, installed.ID); err != nil {
		return installed, fmt.Errorf("extensionlife: install %s: %w", path, err)
	}
	return installed, nil
}
