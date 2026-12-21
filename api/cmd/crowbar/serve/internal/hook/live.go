//go:build testhooks

package hook

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/char2cs/crowbar/api/cmd/crowbar/serve/internal/hook/internal/clock"
	"github.com/char2cs/crowbar/api/cmd/crowbar/serve/internal/hook/internal/crash"
	"github.com/char2cs/crowbar/api/cmd/crowbar/serve/internal/hook/internal/exit"
	"github.com/char2cs/crowbar/api/cmd/crowbar/serve/internal/hook/internal/proxy"
	"github.com/char2cs/crowbar/api/cmd/crowbar/serve/internal/hook/internal/stats"
	"github.com/char2cs/crowbar/api/internal/option"
)

const readyLineFormat = "crowbar: ready address=%s\n"

func New() Hook {
	advancer, wall, budget := clock.New()
	killer := exit.New()
	runner := crash.New()
	reader := stats.New()
	routes := func(next http.Handler) http.Handler {
		return clock.Route(exit.Route(crash.Route(stats.Route(next, reader), runner), killer), advancer)
	}
	return Hook{
		options: []option.Option{
			option.WithClock(wall, budget),
			option.WithExtensionCrash(runner.Bind),
			option.WithExpiredLeases(reader.Bind),
			option.WithBusIdle(reader.BindIdle),
			option.WithCommitHook(killer.Observe),
		},
		announce: announcer(routes),
	}
}

func announcer(
	routes func(http.Handler) http.Handler,
) func(context.Context, io.Writer, string) error {
	return func(
		ctx context.Context,
		w io.Writer,
		address string,
	) error {
		announced, err := proxy.Interpose(ctx, address, routes)
		if err != nil {
			return fmt.Errorf("announce ready: %w", err)
		}
		if _, err = fmt.Fprintf(w, readyLineFormat, announced); err != nil {
			return fmt.Errorf("announce ready: %w", err)
		}
		return nil
	}
}
