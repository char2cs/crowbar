package mcp

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type DispatchRunners interface {
	Verify(
		ctx context.Context,
		token string,
		server string,
	) (
		agent.Caller,
		error,
	)
	VerifyRelay(
		ctx context.Context,
		token string,
		server string,
	) (
		agent.Caller,
		error,
	)
}
