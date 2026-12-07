package shell

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

const opSnapshot = "snapshot"

type Snapshots struct {
	driver caller
}

func NewSnapshots(
	driver caller,
) Snapshots {
	return Snapshots{driver: driver}
}

func (s Snapshots) Snapshot(
	ctx context.Context,
) (
	elements []variant.Element,
	err error,
) {
	reply, err := s.driver.Call(ctx, opSnapshot, nil)
	if err != nil {
		return nil, fmt.Errorf("snapshot: %w", err)
	}
	if err = json.Unmarshal(reply.Elements, &elements); err != nil {
		return nil, fmt.Errorf("snapshot: decode: %w", err)
	}
	return elements, nil
}
