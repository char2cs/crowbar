package killwrite_test

import (
	"errors"
	"net/http"
	"sync"
)

const (
	routeHealth     = "GET /v1/health"
	routeExit       = "POST /testhooks/exit"
	routeOperations = "GET /v1/operations"
	healthOK        = "ok"
)

var errRefused = errors.New("fake daemon: request refused")

type fakeDaemon struct {
	mu        sync.Mutex
	behaviour fakeBehaviour
	store     *fakeStore
}

type fakeHandler func(http.ResponseWriter, *http.Request) error

func (d *fakeDaemon) serve(
	handler fakeHandler,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := handler(w, r)
		switch {
		case err == nil:
		case errors.Is(err, errRefused):
			http.Error(w, err.Error(), http.StatusConflict)
		case errors.Is(err, errNoSpace):
			http.Error(w, err.Error(), http.StatusNotFound)
		default:
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

func (d *fakeDaemon) locked(
	handler fakeHandler,
) http.HandlerFunc {
	return d.serve(func(w http.ResponseWriter, r *http.Request) error {
		d.mu.Lock()
		defer d.mu.Unlock()
		return handler(w, r)
	})
}

func (d *fakeDaemon) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(routeHealth, d.serve(func(w http.ResponseWriter, _ *http.Request) error {
		return reply(w, map[string]string{"status": healthOK})
	}))
	mux.HandleFunc(routeExit, d.locked(d.arm))
	mux.HandleFunc(routeOperations, d.locked(func(w http.ResponseWriter, _ *http.Request) error {
		return reply(w, []any{})
	}))
	d.spaceRoutes(mux)
	d.threadRoutes(mux)
	d.extensionRoutes(mux)
	return mux
}

func (d *fakeDaemon) arm(
	w http.ResponseWriter,
	r *http.Request,
) error {
	body, err := decode[struct {
		Commit int `json:"commit"`
	}](r)
	if err != nil {
		return err
	}
	d.store.armed, d.store.count = body.Commit, 0
	return reply(w, map[string]bool{"armed": true})
}
