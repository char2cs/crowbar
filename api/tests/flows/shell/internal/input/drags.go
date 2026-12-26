package input

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/wire"
)

const (
	opDrag    = "drag"
	fieldFrom = "from"
	fieldTo   = "to"
)

type Drags struct {
	driver wire.Caller
	limit  wire.Patience
}

func NewDrags(
	driver wire.Caller,
	poll time.Duration,
	wait time.Duration,
) Drags {
	return Drags{driver: driver, limit: wire.Patience{Poll: poll, Wait: wait}}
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
