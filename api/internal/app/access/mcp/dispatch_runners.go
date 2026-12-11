package mcp

import (
	"context"
)

type DispatchRunners interface {
	Verify(
		ctx context.Context,
		token string,
		server string,
	) (
		DispatchVerified,
		error,
	)
	VerifyRelay(
		ctx context.Context,
		token string,
		server string,
	) (
		DispatchVerified,
		error,
	)
}
