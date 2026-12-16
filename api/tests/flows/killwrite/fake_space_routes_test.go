package killwrite_test

import (
	"net/http"
	"slices"
)

const (
	routeSpaces       = "GET /v1/spaces"
	routeSpaceCreate  = "POST /v1/spaces"
	routeSpaceDelete  = "DELETE /v1/spaces/{id}"
	routeSpaceTree    = "GET /v1/spaces/{id}/tree"
	routeFolderCreate = "POST /v1/spaces/{id}/folders"
	spacePrefix       = "space-"
)

func (d *fakeDaemon) spaceRoutes(
	mux *http.ServeMux,
) {
	mux.HandleFunc(routeSpaces, d.locked(d.listSpaces))
	mux.HandleFunc(routeSpaceCreate, d.locked(d.createSpace))
	mux.HandleFunc(routeSpaceDelete, d.locked(d.deleteSpace))
	mux.HandleFunc(routeSpaceTree, d.locked(d.spaceTree))
	mux.HandleFunc(routeFolderCreate, d.locked(d.createFolder))
}

func (d *fakeDaemon) listSpaces(
	w http.ResponseWriter,
	_ *http.Request,
) error {
	listed := []map[string]string{}
	for _, held := range d.store.state.Spaces {
		listed = append(listed, map[string]string{"id": held.ID})
	}
	return reply(w, listed)
}

func (d *fakeDaemon) createSpace(
	w http.ResponseWriter,
	_ *http.Request,
) error {
	state := &d.store.state
	created := &fakeSpace{ID: state.next(spacePrefix)}
	state.Spaces = append(state.Spaces, created)
	for _, ext := range state.Extensions {
		created.Folders = append(created.Folders, extensionFolder(ext.ID, created.ID))
	}
	if err := d.store.commit(); err != nil {
		return err
	}
	return reply(w, map[string]string{"id": created.ID})
}

func (d *fakeDaemon) spaceTree(
	w http.ResponseWriter,
	r *http.Request,
) error {
	if d.behaviour.BadTree {
		http.Error(w, "broken", http.StatusInternalServerError)
		return nil
	}
	held, err := d.store.state.space(r.PathValue("id"))
	if err != nil {
		return err
	}
	return reply(w, map[string]any{"folders": held.Folders, "threads": held.Threads})
}

func (d *fakeDaemon) createFolder(
	w http.ResponseWriter,
	r *http.Request,
) error {
	held, err := d.store.state.space(r.PathValue("id"))
	if err != nil {
		return err
	}
	body, err := decode[struct {
		ID string `json:"id"`
	}](r)
	if err != nil {
		return err
	}
	held.Folders = append(held.Folders, fakeFolder{ID: body.ID})
	if err = d.store.commit(); err != nil {
		return err
	}
	return ack(w)
}

func (d *fakeDaemon) deleteSpace(
	w http.ResponseWriter,
	r *http.Request,
) error {
	held, err := d.store.state.space(r.PathValue("id"))
	if err != nil {
		return err
	}
	if d.behaviour.Torn {
		held.Threads, held.Records = nil, nil
		if err = d.store.commit(); err != nil {
			return err
		}
	}
	state := &d.store.state
	state.Spaces = slices.DeleteFunc(state.Spaces, func(candidate *fakeSpace) bool { return candidate == held })
	if err = d.store.commit(); err != nil {
		return err
	}
	if d.behaviour.Twice {
		if err = d.store.commit(); err != nil {
			return err
		}
	}
	return ack(w)
}
