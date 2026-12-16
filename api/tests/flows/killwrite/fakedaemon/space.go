package fakedaemon

import (
	"net/http"
	"slices"
)

func (d *daemon) spaceRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/spaces", d.locked(func(w http.ResponseWriter, _ *http.Request) {
		listed := []map[string]string{}
		for _, held := range d.state.Spaces {
			listed = append(listed, map[string]string{"id": held.ID})
		}
		reply(w, listed)
	}))
	mux.HandleFunc("POST /v1/spaces", d.locked(func(w http.ResponseWriter, _ *http.Request) {
		created := &daemonSpace{ID: d.next("space-")}
		d.state.Spaces = append(d.state.Spaces, created)
		for _, ext := range d.state.Extensions {
			created.Folders = append(created.Folders, extensionFolder(ext.ID, created.ID))
		}
		d.commit()
		reply(w, map[string]string{"id": created.ID})
	}))
	mux.HandleFunc("DELETE /v1/spaces/{id}", d.locked(d.deleteSpace))
	mux.HandleFunc("GET /v1/spaces/{id}/tree", d.locked(func(w http.ResponseWriter, r *http.Request) {
		if d.has("badtree") {
			http.Error(w, "broken", http.StatusInternalServerError)
			return
		}
		held := d.space(r.PathValue("id"))
		reply(w, map[string]any{"folders": held.Folders, "threads": held.Threads})
	}))
	mux.HandleFunc("POST /v1/spaces/{id}/folders", d.locked(func(w http.ResponseWriter, r *http.Request) {
		held := d.space(r.PathValue("id"))
		held.Folders = append(held.Folders, daemonFolder{ID: text(decode(r), "id")})
		d.commit()
		reply(w, map[string]bool{"ok": true})
	}))
}

func (d *daemon) deleteSpace(w http.ResponseWriter, r *http.Request) {
	held := d.space(r.PathValue("id"))
	if d.has("torn") {
		held.Threads, held.Records = nil, nil
		d.commit()
	}
	d.state.Spaces = slices.DeleteFunc(d.state.Spaces, func(candidate *daemonSpace) bool { return candidate == held })
	d.commit()
	if d.has("twice") {
		d.commit()
	}
	reply(w, map[string]bool{"ok": true})
}

func extensionFolder(ext string, space string) daemonFolder {
	return daemonFolder{ID: ext + "-" + space, Owner: ext, OwnerKey: space}
}
