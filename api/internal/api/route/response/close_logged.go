package response

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"os"
)

func CloseLogged(
	ctx context.Context,
	what string,
	c io.Closer,
) {
	err := c.Close()
	if err != nil && !isAlreadyClosed(err) {
		slog.WarnContext(ctx, what, "err", err)
	}
}

func isAlreadyClosed(
	err error,
) bool {
	return errors.Is(err, net.ErrClosed) || errors.Is(err, os.ErrClosed)
}
