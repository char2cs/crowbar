package killwrite_test

import (
	"net/http"
	"slices"
	"strings"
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

func (d *fakeDaemon) extensionRoutes(
	mux *http.ServeMux,
) {
	mux.HandleFunc(routeExtensions, d.locked(func(w http.ResponseWriter, _ *http.Request) error {
		return reply(w, map[string]any{"extensions": d.store.state.Extensions})
	}))
	mux.HandleFunc(routeExtensionInstall, d.locked(d.install))
	mux.HandleFunc(routeExtensionEnable, d.locked(func(w http.ResponseWriter, r *http.Request) error {
		return d.setDesired(w, r, desiredEnabled)
	}))
	mux.HandleFunc(routeExtensionDisable, d.locked(func(w http.ResponseWriter, r *http.Request) error {
		return d.setDesired(w, r, desiredDisabled)
	}))
	mux.HandleFunc(routeExtensionRemove, d.locked(d.uninstall))
}

func (d *fakeDaemon) install(
	w http.ResponseWriter,
	r *http.Request,
) error {
	body, err := decode[struct {
		Path string `json:"path"`
	}](r)
	if err != nil {
		return err
	}
	id, version, _ := strings.Cut(body.Path, versionSeparator)
	state := &d.store.state
	index := slices.IndexFunc(state.Extensions, func(candidate fakeExtension) bool { return candidate.ID == id })
	if index >= 0 {
		state.Extensions[index].Version = version
		if err = d.store.commit(); err != nil {
			return err
		}
		return ack(w)
	}
	state.Extensions = append(state.Extensions, fakeExtension{ID: id, Desired: desiredEnabled, Version: version})
	for _, held := range state.Spaces {
		if !d.behaviour.NoFolder {
			held.Folders = append(held.Folders, extensionFolder(id, held.ID))
		}
	}
	if err = d.store.commit(); err != nil {
		return err
	}
	return ack(w)
}

func (d *fakeDaemon) setDesired(
	w http.ResponseWriter,
	r *http.Request,
	desired string,
) error {
	extensions := d.store.state.Extensions
	for index := range extensions {
		if extensions[index].ID == r.PathValue("id") {
			extensions[index].Desired = desired
		}
	}
	if err := d.store.commit(); err != nil {
		return err
	}
	return ack(w)
}

func (d *fakeDaemon) uninstall(
	w http.ResponseWriter,
	r *http.Request,
) error {
	id := r.PathValue("id")
	state := &d.store.state
	state.Extensions = slices.DeleteFunc(state.Extensions, func(candidate fakeExtension) bool { return candidate.ID == id })
	for _, held := range state.Spaces {
		for index := range held.Folders {
			if held.Folders[index].Owner == id {
				held.Folders[index].Detached = true
			}
		}
	}
	if err := d.store.commit(); err != nil {
		return err
	}
	return ack(w)
}
