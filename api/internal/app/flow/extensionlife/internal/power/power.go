package power

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/apply"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type power struct {
	cancel apply.CommandCancel
	power  apply.CommandPower
	chats  apply.CommandChats
}

func New(
	cancel apply.CommandCancel,
	host apply.CommandPower,
	chats apply.CommandChats,
) Switcher {
	return &power{
		cancel: cancel,
		power:  host,
		chats:  chats,
	}
}

func (l *power) Enable(
	ctx context.Context,
	id extension.ID,
	decision registry.Decision,
) error {
	if err := l.cancel.Cancel(ctx, id); err != nil {
		return fmt.Errorf("extensionlife: enable %s: %w", id, err)
	}
	if err := l.power.Enable(ctx, id, decision); err != nil {
		return fmt.Errorf("extensionlife: enable %s: %w", id, err)
	}
	return nil
}

func (l *power) Disable(
	ctx context.Context,
	id extension.ID,
) error {
	if err := l.power.Disable(ctx, id); err != nil {
		return fmt.Errorf("extensionlife: disable %s: %w", id, err)
	}
	if err := l.chats.HaltOwned(ctx, id); err != nil {
		return fmt.Errorf("extensionlife: disable %s: %w", id, err)
	}
	return nil
}

func (l *power) Restart(
	id extension.ID,
) {
	l.power.Restart(id)
}
