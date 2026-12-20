package handler

import (
	"net/http"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/model"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/wire"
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

type extensionHandlers struct{ *serving.Daemon }

func RegisterExtension(
	mux *http.ServeMux,
	daemon *serving.Daemon,
) {
	d := &extensionHandlers{daemon}
	mux.HandleFunc(routeExtensions, d.Locked(func(
		w http.ResponseWriter,
		_ *http.Request,
	) error {
		return wire.Reply(w, map[string]any{"extensions": d.Store.State.Extensions})
	}))
	mux.HandleFunc(routeExtensionInstall, d.Locked(d.install))
	mux.HandleFunc(routeExtensionEnable, d.Locked(func(
		w http.ResponseWriter,
		r *http.Request,
	) error {
		return d.setDesired(w, r, desiredEnabled)
	}))
	mux.HandleFunc(routeExtensionDisable, d.Locked(func(
		w http.ResponseWriter,
		r *http.Request,
	) error {
		return d.setDesired(w, r, desiredDisabled)
	}))
	mux.HandleFunc(routeExtensionRemove, d.Locked(d.uninstall))
}

func (d *extensionHandlers) install(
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
	state := &d.Store.State
	index := slices.IndexFunc(state.Extensions, func(candidate model.Extension) bool { return candidate.ID == id })
	if index >= 0 {
		state.Extensions[index].Version = version
		if err = d.Store.Commit(); err != nil {
			return err
		}
		return wire.Ack(w)
	}
	state.Extensions = append(state.Extensions, model.Extension{ID: id, Desired: desiredEnabled, Version: version})
	if err = d.Store.Commit(); err != nil {
		return err
	}
	return wire.Ack(w)
}

func (d *extensionHandlers) setDesired(
	w http.ResponseWriter,
	r *http.Request,
	desired string,
) error {
	extensions := d.Store.State.Extensions
	for index := range extensions {
		if extensions[index].ID == r.PathValue("id") {
			extensions[index].Desired = desired
		}
	}
	if err := d.Store.Commit(); err != nil {
		return err
	}
	return wire.Ack(w)
}

func (d *extensionHandlers) uninstall(
	w http.ResponseWriter,
	r *http.Request,
) error {
	id := r.PathValue("id")
	state := &d.Store.State
	state.Extensions = slices.DeleteFunc(state.Extensions, func(candidate model.Extension) bool { return candidate.ID == id })
	for _, held := range state.Spaces {
		held.Detach(id)
	}
	if err := d.Store.Commit(); err != nil {
		return err
	}
	return wire.Ack(w)
}
