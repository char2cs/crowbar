//go:build testhooks

package hook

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
	"strings"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

const (
	lostStreamsEnv = "CROWBAR_TESTHOOKS_LOST_STREAMS"
	streamPath     = "/v1/stream"
	unixNetwork    = "unix"
	unixScheme     = "unix://"
	behindSuffix   = ".up"
	daemonHost     = "crowbar.local"
	flushNow       = -1
	headerTimeout  = 30 * time.Second
)

var ErrBadOutage = errors.New("testhooks: the number of lost streams must be a positive integer")

func loseStreams(
	ctx context.Context,
	address string,
) (
	behind string,
	err error,
) {
	socket, isUnix := strings.CutPrefix(address, unixScheme)
	asked := os.Getenv(lostStreamsEnv)
	if !isUnix || asked == "" {
		return address, nil
	}
	lost, err := strconv.Atoi(asked)
	if err != nil || lost < 1 {
		return "", fmt.Errorf("outage: %q: %w", asked, errors.Join(ErrBadOutage, err))
	}
	moved := socket + behindSuffix
	if err = os.Rename(socket, moved); err != nil {
		return "", fmt.Errorf("outage: %w", err)
	}
	listener, err := (&net.ListenConfig{}).Listen(ctx, unixNetwork, socket)
	if err != nil {
		return "", fmt.Errorf("outage: listen %s: %w", socket, err)
	}
	server := &http.Server{Handler: dropping(lost, moved, forwardTo(moved)), ReadHeaderTimeout: headerTimeout}
	go serveOutage(server, listener)
	return unixScheme + moved, nil
}

func dropping(
	lost int,
	socket string,
	next http.Handler,
) http.Handler {
	remaining := new(atomic.Int64)
	remaining.Store(int64(lost))
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if r.URL.Path != streamPath || remaining.Add(-1) < 0 {
			next.ServeHTTP(w, r)
			return
		}
		if err := dropAfterFirstFrame(w, r, socket); err != nil {
			slog.Error("testhooks: stream not dropped as asked", "err", err)
		}
	})
}

func dropAfterFirstFrame(
	w http.ResponseWriter,
	r *http.Request,
	socket string,
) (
	err error,
) {
	dialer := websocket.Dialer{NetDialContext: dialUnix(socket)}
	upstream, response, err := dialer.DialContext(r.Context(), "ws://"+daemonHost+r.URL.RequestURI(), nil)
	if err != nil {
		return fmt.Errorf("dial the daemon: %w", err)
	}
	defer func() { err = errors.Join(err, upstream.Close(), response.Body.Close()) }()
	kind, first, err := upstream.ReadMessage()
	if err != nil {
		return fmt.Errorf("read the first frame: %w", err)
	}
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	client, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return fmt.Errorf("upgrade: %w", err)
	}
	defer func() { err = errors.Join(err, client.Close()) }()
	return client.WriteMessage(kind, first)
}

func forwardTo(
	socket string,
) http.Handler {
	proxy := httputil.NewSingleHostReverseProxy(&url.URL{Scheme: "http", Host: daemonHost})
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

func serveOutage(
	server *http.Server,
	listener net.Listener,
) {
	if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		slog.Error("testhooks: outage front stopped", "err", err)
	}
}
