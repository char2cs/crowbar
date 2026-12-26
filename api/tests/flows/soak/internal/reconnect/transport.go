package reconnect

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

type Transport interface {
	Resolve(
		version daemon.APIVersion,
		action string,
		args map[string]any,
	) (
		binding.Request,
		error,
	)
	Do(
		ctx context.Context,
		request binding.Request,
	) (
		client.Response,
		error,
	)
}
