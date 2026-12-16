package extensionlife

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func (l *Extensionlife) Enable(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	if err := l.cancel.Cancel(ctx, id); err != nil {
		return fmt.Errorf("extensionlife: enable %s: %w", id, err)
	}
	if err := l.power.Enable(ctx, id); err != nil {
		return fmt.Errorf("extensionlife: enable %s: %w", id, err)
	}
	return nil
}

func (l *Extensionlife) Disable(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	if err := l.power.Disable(ctx, id); err != nil {
		return fmt.Errorf("extensionlife: disable %s: %w", id, err)
	}
	return nil
}

func (l *Extensionlife) Restart(
	id domain.ExtensionID,
) {
	l.power.Restart(id)
}
