package shell

import (
	"context"
	"fmt"
	"time"
)

const (
	opClick     = "click"
	fieldTarget = "target"
	fieldButton = "button"
	fieldCount  = "count"
)

type Clicks struct {
	driver caller
	limit  patience
}

func NewClicks(
	driver caller,
	poll time.Duration,
	wait time.Duration,
) Clicks {
	return Clicks{driver: driver, limit: patience{poll: poll, wait: wait}}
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
	send := func(ctx context.Context) error {
		_, err := c.driver.Call(ctx, opClick, fields)
		return err
	}
	if err := awaiting(ctx, c.limit, awaitsRendering, send); err != nil {
		return fmt.Errorf("click %q: %w", target, err)
	}
	return nil
}
