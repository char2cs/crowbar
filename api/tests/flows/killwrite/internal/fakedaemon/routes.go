package fakedaemon

import (
	"net/http"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/extroute"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/spaceroute"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/threadroute"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/wire"
)

const (
	routeHealth     = "GET /v1/health"
	routeExit       = "POST /testhooks/exit"
	routeOperations = "GET /v1/operations"
	healthOK        = "ok"
)

func routes(
	d *serving.Daemon,
) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(routeHealth, d.Serve(func(
		w http.ResponseWriter,
		_ *http.Request,
	) error {
		return wire.Reply(w, map[string]string{"status": healthOK})
	}))
	mux.HandleFunc(routeExit, d.Locked(func(
		w http.ResponseWriter,
		r *http.Request,
	) error {
		return arm(d, w, r)
	}))
	mux.HandleFunc(routeOperations, d.Locked(func(
		w http.ResponseWriter,
		_ *http.Request,
	) error {
		return wire.Reply(w, []any{})
	}))
	spaceroute.Register(mux, d)
	threadroute.Register(mux, d)
	extroute.Register(mux, d)
	return mux
}

func arm(
	d *serving.Daemon,
	w http.ResponseWriter,
	r *http.Request,
) error {
	body, err := wire.Decode[struct {
		Commit int `json:"commit"`
	}](r)
	if err != nil {
		return err
	}
	d.Store.Armed, d.Store.Count = body.Commit, 0
	return wire.Reply(w, map[string]bool{"armed": true})
}
