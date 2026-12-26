package input

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/wire"
)

const (
	opClick     = "click"
	fieldTarget = "target"
	fieldButton = "button"
	fieldCount  = "count"
)

type Clicks struct {
	driver wire.Caller
	limit  wire.Patience
}

func NewClicks(
	driver wire.Caller,
	poll time.Duration,
	wait time.Duration,
) Clicks {
	return Clicks{driver: driver, limit: wire.Patience{Poll: poll, Wait: wait}}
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
