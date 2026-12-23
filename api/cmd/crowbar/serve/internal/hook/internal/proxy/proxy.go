//go:build testhooks

package proxy

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/cmd/crowbar/serve/internal/hook/internal/outage"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

const (
	unixScheme     = "unix://"
	upstreamScheme = "http"
	hooksSuffix    = ".hooks"
	upstreamHost   = "crowbar.local"
	unixNetwork    = "unix"
	flushNow       = -1
	headerTimeout  = 30 * time.Second
)

func Interpose(
	ctx context.Context,
	address string,
	routes func(http.Handler) http.Handler,
) (
	announced string,
	err error,
) {
	socket, isUnix := strings.CutPrefix(address, unixScheme)
	if !isUnix {
		return address, nil
	}
	resolved, err := home.Resolve()
	if err != nil {
		return "", fmt.Errorf("interpose: resolve home: %w", err)
	}
	daemon, err := outage.Front(ctx, socket)
	if err != nil {
		return "", err
	}
	front := socket + hooksSuffix
	if err = os.Remove(front); err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("interpose: remove stale %s: %w", front, err)
	}
	listener, err := (&net.ListenConfig{}).Listen(ctx, unixNetwork, front)
	if err != nil {
		return "", fmt.Errorf("interpose: listen %s: %w", front, err)
	}
	chain := readsToken(routes(forwardTo(daemon)), resolved.Root())
	server := &http.Server{Handler: new(faults).wrap(readsSegid(chain)), ReadHeaderTimeout: headerTimeout}
	go serveHooks(server, listener)
	return unixScheme + front, nil
}

func forwardTo(
	socket string,
) http.Handler {
	proxy := httputil.NewSingleHostReverseProxy(&url.URL{Scheme: upstreamScheme, Host: upstreamHost})
	proxy.FlushInterval = flushNow
	proxy.Transport = &http.Transport{
		DialContext: func(
			ctx context.Context,
			_ string,
			_ string,
		) (
			net.Conn,
			error,
		) {
			return (&net.Dialer{}).DialContext(ctx, unixNetwork, socket)
		},
	}
	return proxy
}

func serveHooks(
	server *http.Server,
	listener net.Listener,
) {
	if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		slog.Error("testhooks: fault proxy stopped", "err", err)
	}
}
