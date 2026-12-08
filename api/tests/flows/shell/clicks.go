package shell

import (
	"context"
	"fmt"
)

const (
	opClick     = "click"
	fieldTarget = "target"
	fieldButton = "button"
	fieldCount  = "count"
)

type Clicks struct {
	driver caller
}

func NewClicks(
	driver caller,
) Clicks {
	return Clicks{driver: driver}
}

func (c Clicks) Click(
	ctx context.Context,
	target string,
	button string,
	count int,
) error {
	fields := map[string]any{fieldTarget: target}
	if button != "" {
		fields[fieldButton] = button
	}
	if count != 0 {
		fields[fieldCount] = count
	}
	if _, err := c.driver.Call(ctx, opClick, fields); err != nil {
		return fmt.Errorf("click %q: %w", target, err)
	}
	return nil
}
