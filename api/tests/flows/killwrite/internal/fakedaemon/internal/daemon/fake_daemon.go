package daemon

import (
	"errors"
	"net/http"
	"sync"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/behaviour"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/internal/wire"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/internal/world"
)

const (
	routeHealth     = "GET /v1/health"
	routeExit       = "POST /testhooks/exit"
	routeOperations = "GET /v1/operations"
	healthOK        = "ok"
)

var errRefused = errors.New("fake daemon: request refused")

type FakeDaemon struct {
	mu        sync.Mutex
	Behaviour behaviour.FakeBehaviour
	Store     *fakeStore
}

func (d *FakeDaemon) serve(
	handler wire.FakeHandler,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		err := handler(w, r)
		switch {
		case err == nil:
		case errors.Is(err, errRefused):
			http.Error(w, err.Error(), http.StatusConflict)
		case errors.Is(err, world.ErrNoSpace):
			http.Error(w, err.Error(), http.StatusNotFound)
		default:
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

func (d *FakeDaemon) locked(
	handler wire.FakeHandler,
) http.HandlerFunc {
	return d.serve(func(
		w http.ResponseWriter,
		r *http.Request,
	) error {
		d.mu.Lock()
		defer d.mu.Unlock()
		return handler(w, r)
	})
}

func (d *FakeDaemon) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(routeHealth, d.serve(func(
		w http.ResponseWriter,
		_ *http.Request,
	) error {
		return wire.Reply(w, map[string]string{"status": healthOK})
	}))
	mux.HandleFunc(routeExit, d.locked(d.arm))
	mux.HandleFunc(routeOperations, d.locked(func(
		w http.ResponseWriter,
		_ *http.Request,
	) error {
		return wire.Reply(w, []any{})
	}))
	d.spaceRoutes(mux)
	d.threadRoutes(mux)
	d.extensionRoutes(mux)
	return mux
}

func (d *FakeDaemon) arm(
	w http.ResponseWriter,
	r *http.Request,
) error {
	body, err := wire.Decode[struct {
		Commit int `json:"commit"`
	}](r)
	if err != nil {
		return err
	}
	d.Store.armed, d.Store.count = body.Commit, 0
	return wire.Reply(w, map[string]bool{"armed": true})
}
