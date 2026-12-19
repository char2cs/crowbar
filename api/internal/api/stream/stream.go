package stream

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

const (
	CloseGoingAway       = 1001
	CloseUnsupportedData = 1003
)

func Serve(
	ctx context.Context,
	socket ConnSocket,
	hub HandlerHub,
) (
	err error,
) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	c := newConnection(socket)
	defer c.wait()
	defer c.Close(CloseGoingAway, "")
	session, err := hub.Open(c)
	if err != nil {
		return fmt.Errorf("stream: serve: %w", err)
	}
	defer session.Close()
	c.run()
	stop := context.AfterFunc(ctx, func() { c.Close(CloseGoingAway, "") })
	defer stop()
	return readRequests(ctx, socket, c, session)
}

func readRequests(
	ctx context.Context,
	socket ConnSocket,
	c *Connection,
	session DispatchSession,
) (
	err error,
) {
	for {
		var req wire.Request
		if err := socket.ReadJSON(&req); err != nil {
			return endRead(c, err)
		}
		dispatch(ctx, session, c, req)
	}
}

func endRead(
	c *Connection,
	err error,
) (
	ended error,
) {
	if undecodable(err) {
		c.Close(CloseUnsupportedData, "not a request")
	}
	return fmt.Errorf("stream: read: %w", err)
}

func undecodable(
	err error,
) (
	bad bool,
) {
	var syntax *json.SyntaxError
	var mistyped *json.UnmarshalTypeError
	return errors.As(err, &syntax) || errors.As(err, &mistyped)
}
