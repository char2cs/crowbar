package hook

import (
	"context"
	"io"

	"github.com/char2cs/crowbar/api/internal/option"
)

type Hook struct {
	options  []option.Option
	announce func(ctx context.Context, w io.Writer, address string) error
}

func (h Hook) Options() []option.Option {
	return h.options
}

func (h Hook) AnnounceReady(
	ctx context.Context,
	w io.Writer,
	address string,
) error {
	if h.announce == nil {
		return nil
	}
	return h.announce(ctx, w, address)
}
