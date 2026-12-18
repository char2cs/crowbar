package daemon

import (
	"net/http"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/internal/wire"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/internal/world"
)

const (
	routeSpaces       = "GET /v1/spaces"
	routeSpaceCreate  = "POST /v1/spaces"
	routeSpaceDelete  = "DELETE /v1/spaces/{id}"
	routeSpaceTree    = "GET /v1/spaces/{id}/tree"
	routeFolderCreate = "POST /v1/spaces/{id}/folders"
	spacePrefix       = "space-"
)

func (d *FakeDaemon) spaceRoutes(
	mux *http.ServeMux,
) {
	mux.HandleFunc(routeSpaces, d.locked(d.listSpaces))
	mux.HandleFunc(routeSpaceCreate, d.locked(d.createSpace))
	mux.HandleFunc(routeSpaceDelete, d.locked(d.deleteSpace))
	mux.HandleFunc(routeSpaceTree, d.locked(d.spaceTree))
	mux.HandleFunc(routeFolderCreate, d.locked(d.createFolder))
}

func (d *FakeDaemon) listSpaces(
	w http.ResponseWriter,
	_ *http.Request,
) error {
	listed := []map[string]string{}
	for _, held := range d.Store.state.Spaces {
		listed = append(listed, map[string]string{"id": held.ID})
	}
	return wire.Reply(w, listed)
}

func (d *FakeDaemon) createSpace(
	w http.ResponseWriter,
	_ *http.Request,
) error {
	state := &d.Store.state
	created := &world.FakeSpace{ID: state.Next(spacePrefix)}
	state.Spaces = append(state.Spaces, created)
	for _, ext := range state.Extensions {
		created.Folders = append(created.Folders, world.ExtensionFolder(ext.ID, created.ID))
	}
	if err := d.Store.commit(); err != nil {
		return err
	}
	return wire.Reply(w, map[string]string{"id": created.ID})
}

func (d *FakeDaemon) spaceTree(
	w http.ResponseWriter,
	r *http.Request,
) error {
	if d.Behaviour.BadTree {
		http.Error(w, "broken", http.StatusInternalServerError)
		return nil
	}
	held, err := d.Store.state.Space(r.PathValue("id"))
	if err != nil {
		return err
	}
	return wire.Reply(w, map[string]any{"folders": held.Folders, "threads": held.Threads})
}

func (d *FakeDaemon) createFolder(
	w http.ResponseWriter,
	r *http.Request,
) error {
	held, err := d.Store.state.Space(r.PathValue("id"))
	if err != nil {
		return err
	}
	body, err := wire.Decode[struct {
		ID string `json:"id"`
	}](r)
	if err != nil {
		return err
	}
	held.Folders = append(held.Folders, world.FakeFolder{ID: body.ID})
	if err = d.Store.commit(); err != nil {
		return err
	}
	return wire.Ack(w)
}

func (d *FakeDaemon) deleteSpace(
	w http.ResponseWriter,
	r *http.Request,
) error {
	held, err := d.Store.state.Space(r.PathValue("id"))
	if err != nil {
		return err
	}
	if d.Behaviour.Torn {
		held.Threads, held.Records = nil, nil
		if err = d.Store.commit(); err != nil {
			return err
		}
	}
	state := &d.Store.state
	state.Spaces = slices.DeleteFunc(state.Spaces, func(candidate *world.FakeSpace) bool { return candidate == held })
	if err = d.Store.commit(); err != nil {
		return err
	}
	if d.Behaviour.Twice {
		if err = d.Store.commit(); err != nil {
			return err
		}
	}
	return wire.Ack(w)
}
