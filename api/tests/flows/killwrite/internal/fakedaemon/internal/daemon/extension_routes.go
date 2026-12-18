package daemon

import (
	"net/http"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/internal/wire"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/internal/world"
)

const (
	routeExtensions       = "GET /v1/extensions"
	routeExtensionInstall = "POST /v1/extensions"
	routeExtensionEnable  = "POST /v1/extensions/{id}/enable"
	routeExtensionDisable = "POST /v1/extensions/{id}/disable"
	routeExtensionRemove  = "DELETE /v1/extensions/{id}"
	desiredEnabled        = "enabled"
	desiredDisabled       = "disabled"
	versionSeparator      = "@"
)

func (d *FakeDaemon) extensionRoutes(
	mux *http.ServeMux,
) {
	mux.HandleFunc(routeExtensions, d.locked(func(
		w http.ResponseWriter,
		_ *http.Request,
	) error {
		return wire.Reply(w, map[string]any{"extensions": d.Store.state.Extensions})
	}))
	mux.HandleFunc(routeExtensionInstall, d.locked(d.install))
	mux.HandleFunc(routeExtensionEnable, d.locked(func(
		w http.ResponseWriter,
		r *http.Request,
	) error {
		return d.setDesired(w, r, desiredEnabled)
	}))
	mux.HandleFunc(routeExtensionDisable, d.locked(func(
		w http.ResponseWriter,
		r *http.Request,
	) error {
		return d.setDesired(w, r, desiredDisabled)
	}))
	mux.HandleFunc(routeExtensionRemove, d.locked(d.uninstall))
}

func (d *FakeDaemon) install(
	w http.ResponseWriter,
	r *http.Request,
) error {
	body, err := wire.Decode[struct {
		Path string `json:"path"`
	}](r)
	if err != nil {
		return err
	}
	id, version, _ := strings.Cut(body.Path, versionSeparator)
	state := &d.Store.state
	index := slices.IndexFunc(state.Extensions, func(candidate world.FakeExtension) bool { return candidate.ID == id })
	if index >= 0 {
		state.Extensions[index].Version = version
		if err = d.Store.commit(); err != nil {
			return err
		}
		return wire.Ack(w)
	}
	state.Extensions = append(state.Extensions, world.FakeExtension{ID: id, Desired: desiredEnabled, Version: version})
	if err = d.Store.commit(); err != nil {
		return err
	}
	return wire.Ack(w)
}

func (d *FakeDaemon) setDesired(
	w http.ResponseWriter,
	r *http.Request,
	desired string,
) error {
	extensions := d.Store.state.Extensions
	for index := range extensions {
		if extensions[index].ID == r.PathValue("id") {
			extensions[index].Desired = desired
		}
	}
	if err := d.Store.commit(); err != nil {
		return err
	}
	return wire.Ack(w)
}

func (d *FakeDaemon) uninstall(
	w http.ResponseWriter,
	r *http.Request,
) error {
	id := r.PathValue("id")
	state := &d.Store.state
	state.Extensions = slices.DeleteFunc(state.Extensions, func(candidate world.FakeExtension) bool { return candidate.ID == id })
	for _, held := range state.Spaces {
		held.Detach(id)
	}
	if err := d.Store.commit(); err != nil {
		return err
	}
	return wire.Ack(w)
}
