package hook

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/core/hookurl"
)

type Endpoint struct {
	home string
}

func NewEndpoint(
	home string,
) *Endpoint {
	return &Endpoint{home: home}
}

func (e *Endpoint) Inject(
	ctx context.Context,
	sink BaseSink,
) {
	base, err := hookurl.Read(e.home)
	if err != nil {
		slog.ErrorContext(ctx, "hook: the listener is not published; this CLI's hooks will not reach the daemon",
			"home", e.home, "err", err)
		base = ""
	}
	sink.SetHookBase(base)
}
