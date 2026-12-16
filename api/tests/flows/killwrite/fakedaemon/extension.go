package fakedaemon

import (
	"net/http"
	"slices"
	"strings"
)

func (d *daemon) extensionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/extensions", d.locked(func(w http.ResponseWriter, _ *http.Request) {
		reply(w, map[string]any{"extensions": d.state.Extensions})
	}))
	mux.HandleFunc("POST /v1/extensions", d.locked(d.install))
	mux.HandleFunc("POST /v1/extensions/{id}/enable", d.locked(func(w http.ResponseWriter, r *http.Request) { d.setDesired(w, r, "enabled") }))
	mux.HandleFunc("POST /v1/extensions/{id}/disable", d.locked(func(w http.ResponseWriter, r *http.Request) { d.setDesired(w, r, "disabled") }))
	mux.HandleFunc("DELETE /v1/extensions/{id}", d.locked(d.uninstall))
}

func (d *daemon) install(w http.ResponseWriter, r *http.Request) {
	id, version, _ := strings.Cut(text(decode(r), "path"), "@")
	index := slices.IndexFunc(d.state.Extensions, func(candidate daemonExtension) bool { return candidate.ID == id })
	if index >= 0 {
		d.state.Extensions[index].Version = version
		d.commit()
		reply(w, map[string]bool{"ok": true})
		return
	}
	d.state.Extensions = append(d.state.Extensions, daemonExtension{ID: id, Desired: "enabled", Version: version})
	for _, held := range d.state.Spaces {
		if !d.has("nofolder") {
			held.Folders = append(held.Folders, extensionFolder(id, held.ID))
		}
	}
	d.commit()
	reply(w, map[string]bool{"ok": true})
}

func (d *daemon) setDesired(w http.ResponseWriter, r *http.Request, desired string) {
	for index := range d.state.Extensions {
		if d.state.Extensions[index].ID == r.PathValue("id") {
			d.state.Extensions[index].Desired = desired
		}
	}
	d.commit()
	reply(w, map[string]bool{"ok": true})
}

func (d *daemon) uninstall(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	d.state.Extensions = slices.DeleteFunc(d.state.Extensions, func(candidate daemonExtension) bool { return candidate.ID == id })
	for _, held := range d.state.Spaces {
		for index := range held.Folders {
			if held.Folders[index].Owner == id {
				held.Folders[index].Detached = true
			}
		}
	}
	d.commit()
	reply(w, map[string]bool{"ok": true})
}
