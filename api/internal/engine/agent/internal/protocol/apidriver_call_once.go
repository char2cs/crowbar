package protocol

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func CallApidriverOnce(
	ctx context.Context,
	d *descriptor.Descriptor,
	dial ApidriverDial,
	method string,
	params map[string]any,
) (
	json.RawMessage,
	error,
) {
	transport, err := dial(ctx)
	if err != nil {
		return nil, fmt.Errorf("apidriver: %s dial: %w", d.ID, err)
	}
	conn := NewJSONRPCTransport(transport)
	defer func() {
		if err := conn.Close(); err != nil {
			slog.WarnContext(ctx, "apidriver: close one-off call", "provider", d.ID, "err", err)
		}
	}()
	if err := apidriverHandshake(ctx, d, conn); err != nil {
		return nil, err
	}
	raw, err := conn.Call(ctx, method, params)
	if err != nil {
		return nil, fmt.Errorf("apidriver: %s: %s: %w", d.ID, method, err)
	}
	return raw, nil
}
