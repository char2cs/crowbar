//go:build testhooks

package outage

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync/atomic"

	"github.com/gorilla/websocket"
)

const streamPath = "/v1/stream"

func dropping(
	lost int,
	daemon string,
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
		if err := dropAfterFirstFrame(w, r, daemon); err != nil {
			slog.Error("testhooks: stream not dropped as asked", "err", err)
		}
	})
}

func dropAfterFirstFrame(
	w http.ResponseWriter,
	r *http.Request,
	daemon string,
) (
	err error,
) {
	dialer := websocket.Dialer{NetDialContext: dialUnix(daemon)}
	upstream, response, err := dialer.DialContext(r.Context(), "ws://crowbar.local"+r.URL.RequestURI(), nil)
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
