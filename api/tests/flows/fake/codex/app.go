package codex

import (
	"context"
	"io"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/port"

	"github.com/char2cs/crowbar/api/tests/flows/fake"
)

type app struct {
	plan     fake.Script
	pace     port.Pacer
	ids      port.Minter
	sessions port.Sessions
	tools    port.Tools
}

func (a *app) Serve(
	ctx context.Context,
	in io.Reader,
	out io.Writer,
) error {
	return newConnection(a, out).serve(ctx, in)
}
