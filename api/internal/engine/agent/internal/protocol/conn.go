package protocol

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiframe"
)

type Conn interface {
	Events() <-chan apiframe.Event
	Reply(askID json.RawMessage, rendered []byte) error
	Close() error
	Overflowed() bool
	EstablishSession(ctx context.Context, canonical string, values map[string]string) (map[string]string, error)
	Dispatch(ctx context.Context, canonical string, values map[string]string) (map[string]string, error)
	Send(ctx context.Context, canonical string, values map[string]string) error
	InjectAt(ctx context.Context, at string, values map[string]string) error
}

type apiConn struct{ drv *apiclient.Driver }

func (c *apiConn) Events() <-chan apiframe.Event { return c.drv.Events() }

func (c *apiConn) Reply(
	askID json.RawMessage,
	rendered []byte,
) error {
	return c.drv.Reply(askID, rendered)
}

func (c *apiConn) Close() error { return c.drv.Close() }

func (c *apiConn) Overflowed() bool { return c.drv.Overflowed() }

func (c *apiConn) EstablishSession(
	ctx context.Context,
	canonical string,
	values map[string]string,
) (
	map[string]string,
	error,
) {
	return c.drv.EstablishSession(ctx, canonical, values)
}

func (c *apiConn) Dispatch(
	ctx context.Context,
	canonical string,
	values map[string]string,
) (
	map[string]string,
	error,
) {
	return c.drv.Dispatch(ctx, canonical, values)
}

func (c *apiConn) Send(
	ctx context.Context,
	canonical string,
	values map[string]string,
) error {
	return c.drv.Send(ctx, canonical, values)
}

func (c *apiConn) InjectAt(
	ctx context.Context,
	at string,
	values map[string]string,
) error {
	return c.drv.InjectAt(ctx, at, values)
}
