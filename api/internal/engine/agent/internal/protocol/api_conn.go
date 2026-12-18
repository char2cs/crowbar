package protocol

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiframe"
)

type APIConn struct{ drv *apiclient.ApidriverDriver }

func (c *APIConn) Events() <-chan apiframe.ApidriverEvent { return c.drv.Events() }

func (c *APIConn) Reply(
	askID json.RawMessage,
	rendered []byte,
) error {
	return c.drv.Reply(askID, rendered)
}

func (c *APIConn) Close() error { return c.drv.Close() }

func (c *APIConn) Overflowed() bool { return c.drv.Overflowed() }

func (c *APIConn) EstablishSession(
	ctx context.Context,
	canonical string,
	values map[string]string,
) (
	map[string]string,
	error,
) {
	return c.drv.EstablishSession(ctx, canonical, values)
}

func (c *APIConn) Dispatch(
	ctx context.Context,
	canonical string,
	values map[string]string,
) (
	map[string]string,
	error,
) {
	return c.drv.Dispatch(ctx, canonical, values)
}

func (c *APIConn) Send(
	ctx context.Context,
	canonical string,
	values map[string]string,
) error {
	return c.drv.Send(ctx, canonical, values)
}

func (c *APIConn) InjectAt(
	ctx context.Context,
	at string,
	values map[string]string,
) error {
	return c.drv.InjectAt(ctx, at, values)
}
