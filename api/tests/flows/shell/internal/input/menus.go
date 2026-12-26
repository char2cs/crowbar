package input

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/wire"
)

const (
	opMenu    = "menu"
	fieldPath = "path"
)

type Menus struct {
	driver wire.Caller
}

func NewMenus(
	driver wire.Caller,
) Menus {
	return Menus{driver: driver}
}

func (m Menus) Activate(
	ctx context.Context,
	path []string,
) error {
	if _, err := m.driver.Call(ctx, opMenu, map[string]any{fieldPath: path}); err != nil {
		return fmt.Errorf("menu %q: %w", path, err)
	}
	return nil
}
