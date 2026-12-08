package shell

import (
	"context"
	"fmt"
)

const (
	opDrag    = "drag"
	fieldFrom = "from"
	fieldTo   = "to"
)

type Drags struct {
	driver caller
}

func NewDrags(
	driver caller,
) Drags {
	return Drags{driver: driver}
}

func (d Drags) Drag(
	ctx context.Context,
	from string,
	to string,
) error {
	fields := map[string]any{fieldFrom: from, fieldTo: to}
	if _, err := d.driver.Call(ctx, opDrag, fields); err != nil {
		return fmt.Errorf("drag %q to %q: %w", from, to, err)
	}
	return nil
}
