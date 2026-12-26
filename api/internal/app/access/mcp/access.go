package mcp

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/mcpview"
)

type Access interface {
	Runner(
		ctx context.Context,
		req mcpview.Request,
	) (
		mcpview.Response,
		error,
	)
	Relay(
		ctx context.Context,
		req mcpview.Request,
	) (
		mcpview.Response,
		error,
	)
	Stream(
		ctx context.Context,
		req mcpview.Request,
	) (
		notices <-chan []byte,
		err error,
	)
	Start(
		ctx context.Context,
	) error
}
