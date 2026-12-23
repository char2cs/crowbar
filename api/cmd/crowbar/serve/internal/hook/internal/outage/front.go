//go:build testhooks

package outage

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
	"strconv"
	"time"
)

const (
	Env           = "CROWBAR_TESTHOOKS_LOST_STREAMS"
	HeaderTimeout = 30 * time.Second

	unixNetwork  = "unix"
	behindSuffix = ".up"
	flushNow     = -1
)

var ErrBadOutage = errors.New("testhooks: the number of lost streams must be a positive integer")

func Front(
	ctx context.Context,
	socket string,
) (
	daemon string,
	err error,
) {
	asked := os.Getenv(Env)
	if asked == "" {
		return socket, nil
	}
	lost, err := strconv.Atoi(asked)
	if err != nil || lost < 1 {
		return "", fmt.Errorf("outage: %q: %w", asked, errors.Join(ErrBadOutage, err))
	}
	daemon = socket + behindSuffix
	if err = os.Rename(socket, daemon); err != nil {
		return "", fmt.Errorf("outage: %w", err)
	}
	listener, err := (&net.ListenConfig{}).Listen(ctx, unixNetwork, socket)
	if err != nil {
		return "", fmt.Errorf("outage: listen %s: %w", socket, err)
	}
	server := &http.Server{Handler: dropping(lost, daemon, forwardTo(daemon)), ReadHeaderTimeout: HeaderTimeout}
	go serve(server, listener)
	return daemon, nil
}

func forwardTo(
	socket string,
) http.Handler {
	proxy := httputil.NewSingleHostReverseProxy(&url.URL{Scheme: "http", Host: "crowbar.local"})
	proxy.FlushInterval = flushNow
	proxy.Transport = &http.Transport{DialContext: dialUnix(socket)}
	return proxy
}

func dialUnix(
	socket string,
) func(context.Context, string, string) (net.Conn, error) {
	return func(
		ctx context.Context,
		_ string,
		_ string,
	) (
		net.Conn,
		error,
	) {
		return (&net.Dialer{}).DialContext(ctx, unixNetwork, socket)
	}
}

func serve(
	server *http.Server,
	listener net.Listener,
) {
	if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		slog.Error("testhooks: outage front stopped", "err", err)
	}
}
