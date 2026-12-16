package fakedaemon

import (
	"encoding/json"
	"net/http"
	"os"
	"slices"
	"strconv"
	"sync"
	"syscall"
)

const (
	stateFile    = "daemon.json"
	killedStatus = 137
	crashStatus  = 3
)

type daemon struct {
	mu    sync.Mutex
	flags []string
	state daemonState
	armed int
	count int
}

func (d *daemon) has(flag string) bool {
	return slices.Contains(d.flags, flag)
}

func (d *daemon) commit() {
	d.count++
	if d.armed > 0 && d.count == d.armed && !(d.has("skip1") && d.armed == 1) {
		d.die()
	}
	data, _ := json.Marshal(d.state)
	_ = os.WriteFile(stateFile, data, 0o600)
}

func (d *daemon) die() {
	if d.has("crash") {
		syscall.Exit(crashStatus)
	}
	if d.has("sigkill") {
		_ = syscall.Kill(syscall.Getpid(), syscall.SIGKILL)
	}
	syscall.Exit(killedStatus)
}

func (d *daemon) space(id string) *daemonSpace {
	for _, held := range d.state.Spaces {
		if held.ID == id {
			return held
		}
	}
	return nil
}

func (d *daemon) next(prefix string) string {
	d.state.Serial++
	return prefix + strconv.Itoa(d.state.Serial)
}

func reply(w http.ResponseWriter, data any) {
	_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
}

func decode(r *http.Request) map[string]any {
	body := map[string]any{}
	_ = json.NewDecoder(r.Body).Decode(&body)
	return body
}

func text(body map[string]any, key string) string {
	value, _ := body[key].(string)
	return value
}

func (d *daemon) locked(handler func(http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		d.mu.Lock()
		defer d.mu.Unlock()
		handler(w, r)
	}
}

func (d *daemon) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health", func(w http.ResponseWriter, _ *http.Request) { reply(w, map[string]string{"status": "ok"}) })
	mux.HandleFunc("POST /testhooks/exit", d.locked(d.arm))
	mux.HandleFunc("GET /v1/operations", d.locked(func(w http.ResponseWriter, _ *http.Request) { reply(w, []any{}) }))
	d.spaceRoutes(mux)
	d.threadRoutes(mux)
	d.extensionRoutes(mux)
	return mux
}

func (d *daemon) arm(w http.ResponseWriter, r *http.Request) {
	d.armed, d.count = int(decodeNumber(decode(r), "commit")), 0
	reply(w, map[string]bool{"armed": true})
}

func decodeNumber(body map[string]any, key string) float64 {
	value, _ := body[key].(float64)
	return value
}
