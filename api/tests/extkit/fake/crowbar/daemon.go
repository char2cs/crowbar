package crowbar

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync/atomic"
	"syscall"

	"github.com/gorilla/websocket"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/tests/extkit/session/engine"
)

func serve() int {
	socket, err := freeSocket()
	if err != nil {
		return 1
	}
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", socket)
	if err != nil {
		return 1
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM)
	server := &http.Server{Handler: newDaemon(), ReadHeaderTimeout: TestWindow}
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()
	if _, err := fmt.Fprintln(os.Stdout, "crowbar: ready address=unix://"+socket); err != nil {
		return 1
	}
	select {
	case <-stop:
		return 0
	case err := <-served:
		logFailure(err)
		return 1
	}
}

func freeSocket() (
	socket string,
	err error,
) {
	homeDir, err := home.Resolve()
	if err != nil {
		return "", fmt.Errorf("free socket: %w", err)
	}
	root, err := os.OpenRoot(homeDir.Root())
	if err != nil {
		return "", fmt.Errorf("free socket: %w", err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	if err = root.RemoveAll(fakeSocketName); err != nil {
		return "", fmt.Errorf("free socket: %w", err)
	}
	return filepath.Join(homeDir.Root(), fakeSocketName), nil
}

type daemon struct {
	armed   atomic.Bool
	pending atomic.Bool
}

func newDaemon() http.Handler {
	state := &daemon{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health", state.reply(`{"status":"ok"}`))
	mux.HandleFunc("POST /v1/extensions/{id}/{verb}", state.reply(`"ok"`))
	mux.HandleFunc("POST /v1/ext/{id}/action", state.action)
	mux.HandleFunc("GET /v1/ext/{id}/status", state.reply(`{"state":"on"}`))
	mux.HandleFunc("POST /v1/relays/{relay}/mcp/{server}", state.relay)
	mux.HandleFunc("POST /testhooks/exit", state.arm)
	mux.HandleFunc("DELETE /testhooks/exit", state.disarm)
	mux.HandleFunc("GET /testhooks/rest", state.settle)
	mux.HandleFunc("GET /v1/stream", state.stream)
	return mux
}

func (f *daemon) reply(
	data string,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		write(w, []byte(`{"success":true,"data":`+data+`}`))
	}
}

func (f *daemon) arm(
	w http.ResponseWriter,
	r *http.Request,
) {
	var body struct{ Fact string }
	if json.NewDecoder(r.Body).Decode(&body) != nil || body.Fact == "" {
		http.Error(w, "bad", http.StatusBadRequest)
		return
	}
	f.armed.Store(true)
	w.WriteHeader(http.StatusNoContent)
}

func (f *daemon) disarm(
	w http.ResponseWriter,
	_ *http.Request,
) {
	f.armed.Store(false)
	w.WriteHeader(http.StatusNoContent)
}

func (f *daemon) settle(
	w http.ResponseWriter,
	_ *http.Request,
) {
	if f.pending.Swap(false) && f.armed.Load() {
		os.Exit(engine.KillExitCode)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (f *daemon) action(
	w http.ResponseWriter,
	r *http.Request,
) {
	var body struct{ ID string }
	decoded := json.NewDecoder(r.Body).Decode(&body) == nil
	if body.ID == LaterAction {
		f.pending.Store(true)
		f.reply(`{}`)(w, r)
		return
	}
	if f.armed.Load() {
		os.Exit(engine.KillExitCode)
	}
	if !decoded || body.ID == "refused" {
		w.WriteHeader(http.StatusConflict)
		write(w, []byte(`{"success":false,"code":"conflict","error":"refused"}`))
		return
	}
	f.reply(`{"value":"did-`+body.ID+`"}`)(w, r)
}

func (f *daemon) relay(
	w http.ResponseWriter,
	r *http.Request,
) {
	var body struct{ RPC json.RawMessage }
	logFailure(json.NewDecoder(r.Body).Decode(&body))
	f.reply(`{"rpc":`+string(body.RPC)+`}`)(w, r)
}

func (f *daemon) stream(
	w http.ResponseWriter,
	r *http.Request,
) {
	conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer func() { logFailure(conn.Close()) }()
	var sub map[string]string
	if conn.ReadJSON(&sub) != nil {
		return
	}
	for _, frame := range []string{`{"event":"noise"}`, `{"event":"` + sub["scope"] + `"}`} {
		if conn.WriteMessage(websocket.TextMessage, []byte(frame)) != nil {
			return
		}
	}
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
	}
}

func write(
	w http.ResponseWriter,
	raw []byte,
) {
	_, err := w.Write(raw)
	logFailure(err)
}

func logFailure(
	err error,
) {
	if err != nil {
		slog.Error("fake engine", "error", err)
	}
}
