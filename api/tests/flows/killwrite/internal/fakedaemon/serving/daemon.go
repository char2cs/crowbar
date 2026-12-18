package serving

import (
	"errors"
	"net/http"
	"sync"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/flags"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/model"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/persist"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/wire"
)

var ErrRefused = errors.New("fake daemon: request refused")

type Daemon struct {
	Mu        sync.Mutex
	Behaviour flags.Set
	Store     *persist.Store
}

func (d *Daemon) Serve(
	handler wire.Handler,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		err := handler(w, r)
		switch {
		case err == nil:
		case errors.Is(err, ErrRefused):
			http.Error(w, err.Error(), http.StatusConflict)
		case errors.Is(err, model.ErrNoSpace):
			http.Error(w, err.Error(), http.StatusNotFound)
		default:
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

func (d *Daemon) Locked(
	handler wire.Handler,
) http.HandlerFunc {
	return d.Serve(func(
		w http.ResponseWriter,
		r *http.Request,
	) error {
		d.Mu.Lock()
		defer d.Mu.Unlock()
		return handler(w, r)
	})
}
