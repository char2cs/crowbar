package fakedaemon

import (
	"net/http"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/handler"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/model"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/wire"
)

const (
	routeHealth     = "GET /v1/health"
	routeExit       = "POST /testhooks/exit"
	routeOperations = "GET /v1/operations"
	createKind      = "thread.create"
	createState     = "succeeded"
	refusedState    = "cancelled"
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
		return wire.Reply(w, created(&d.Store.State))
	}))
	handler.RegisterSpace(mux, d)
	handler.RegisterThread(mux, d)
	handler.RegisterExtension(mux, d)
	return mux
}

func created(
	state *model.State,
) (
	listed []map[string]string,
) {
	listed = []map[string]string{}
	for _, held := range state.Spaces {
		for _, record := range held.Records {
			listed = append(listed, create(record.ID, createState))
		}
		for _, refused := range held.Refused {
			listed = append(listed, create(refused, refusedState))
		}
	}
	return listed
}

func create(
	thread string,
	state string,
) map[string]string {
	return map[string]string{"id": thread, "kind": createKind, "state": state, "threadId": thread}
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
