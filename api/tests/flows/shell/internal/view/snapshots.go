package view

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/wire"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
)

const opSnapshot = "snapshot"

type Snapshots struct {
	driver wire.Caller
}

func NewSnapshots(
	driver wire.Caller,
) Snapshots {
	return Snapshots{driver: driver}
}

func (s Snapshots) Snapshot(
	ctx context.Context,
) (
	elements []observe.Element,
	err error,
) {
	reply, err := s.driver.Call(ctx, opSnapshot, nil)
	if err != nil {
		return nil, fmt.Errorf("snapshot: %w", err)
	}
	return reply.Listing(), nil
}
