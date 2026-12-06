package codex

import (
	"context"
	"io"
)

type Server interface {
	Serve(
		ctx context.Context,
		in io.Reader,
		out io.Writer,
	) error
}
