package shell

import (
	"context"
	"fmt"
)

const (
	opMenu    = "menu"
	fieldPath = "path"
)

type Menus struct {
	driver caller
}

func NewMenus(
	driver caller,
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
