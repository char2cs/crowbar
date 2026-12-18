package codex

import (
	"context"
	"io"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/port"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

type app struct {
	plan     script.Script
	pace     port.Pacer
	ids      port.Minter
	sessions port.Sessions
}

func (a *app) Serve(
	ctx context.Context,
	in io.Reader,
	out io.Writer,
) error {
	return newConnection(a, out).serve(ctx, in)
}
