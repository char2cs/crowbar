package transport

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/transport/connection"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

func Serve(
	ctx context.Context,
	socket connection.Socket,
	hub HandlerHub,
) (
	err error,
) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	c := connection.New(socket)
	defer c.Wait()
	defer c.Close(connection.CloseGoingAway, "")
	session, err := hub.Open(c)
	if err != nil {
		return fmt.Errorf("stream: serve: %w", err)
	}
	defer session.Close()
	c.Run()
	stop := context.AfterFunc(ctx, func() { c.Close(connection.CloseGoingAway, "") })
	defer stop()
	return readRequests(ctx, socket, c, session)
}

func readRequests(
	ctx context.Context,
	socket connection.Socket,
	c *connection.Link,
	session Session,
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
	c *connection.Link,
	err error,
) (
	ended error,
) {
	if undecodable(err) {
		c.Close(connection.CloseUnsupportedData, "not a request")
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
