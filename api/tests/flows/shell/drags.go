package shell

import (
	"context"
	"fmt"
	"time"
)

const (
	opDrag    = "drag"
	fieldFrom = "from"
	fieldTo   = "to"
)

type Drags struct {
	driver caller
	limit  patience
}

func NewDrags(
	driver caller,
	poll time.Duration,
	wait time.Duration,
) Drags {
	return Drags{driver: driver, limit: patience{poll: poll, wait: wait}}
}

func (d Drags) Drag(
	ctx context.Context,
	from string,
	to string,
) error {
	fields := map[string]any{fieldFrom: from, fieldTo: to}
	send := func(ctx context.Context) error {
		_, err := d.driver.Call(ctx, opDrag, fields)
		return err
	}
	if err := awaiting(ctx, d.limit, awaitsRendering, send); err != nil {
		return fmt.Errorf("drag %q to %q: %w", from, to, err)
	}
	return nil
}
