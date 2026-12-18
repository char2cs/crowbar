package dispatch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/conn"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func Serve(
	ctx context.Context,
	socket conn.ConnSocket,
	hub HandlerHub,
) (
	err error,
) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	c := conn.NewConnection(socket)
	defer c.Wait()
	defer c.Close(conn.CloseGoingAway, "")
	session, err := hub.Open(c)
	if err != nil {
		return fmt.Errorf("stream: serve: %w", err)
	}
	defer session.Close()
	c.Run()
	stop := context.AfterFunc(ctx, func() { c.Close(conn.CloseGoingAway, "") })
	defer stop()
	return readRequests(ctx, socket, c, session)
}

func readRequests(
	ctx context.Context,
	socket conn.ConnSocket,
	c *conn.Connection,
	session DispatchSession,
) (
	err error,
) {
	for {
		var req event.Request
		if err := socket.ReadJSON(&req); err != nil {
			return endRead(c, err)
		}
		dispatch(ctx, session, c, req)
	}
}

func endRead(
	c *conn.Connection,
	err error,
) (
	ended error,
) {
	if undecodable(err) {
		c.Close(conn.CloseUnsupportedData, "not a request")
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
