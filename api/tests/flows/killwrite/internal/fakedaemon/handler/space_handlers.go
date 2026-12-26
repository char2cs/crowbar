package handler

import (
	"net/http"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/model"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/wire"
)

const (
	routeSpaces       = "GET /v1/spaces"
	routeSpaceCreate  = "POST /v1/spaces"
	routeSpaceDelete  = "DELETE /v1/spaces/{id}"
	routeSpaceTree    = "GET /v1/spaces/{id}/tree"
	routeFolderCreate = "POST /v1/spaces/{id}/folders"
)

type spaceHandlers struct{ *serving.Daemon }

func RegisterSpace(
	mux *http.ServeMux,
	daemon *serving.Daemon,
) {
	d := &spaceHandlers{daemon}
	mux.HandleFunc(routeSpaces, d.Locked(d.listSpaces))
	mux.HandleFunc(routeSpaceCreate, d.Locked(d.createSpace))
	mux.HandleFunc(routeSpaceDelete, d.Locked(d.deleteSpace))
	mux.HandleFunc(routeSpaceTree, d.Locked(d.spaceTree))
	mux.HandleFunc(routeFolderCreate, d.Locked(d.createFolder))
}

func (d *spaceHandlers) listSpaces(
	w http.ResponseWriter,
	_ *http.Request,
) error {
	if d.Behaviour.Later {
		if err := d.Store.FinishBoot(); err != nil {
			return err
		}
	}
	listed := []map[string]string{}
	for _, held := range d.Store.State.Spaces {
		listed = append(listed, map[string]string{"id": held.ID})
	}
	return wire.Reply(w, listed)
}

func (d *spaceHandlers) createSpace(
	w http.ResponseWriter,
	_ *http.Request,
) error {
	state := &d.Store.State
	created := &model.Space{ID: state.Next(model.SpacePrefix)}
	state.Spaces = append(state.Spaces, created)
	for _, ext := range state.Extensions {
		created.Folders = append(created.Folders, model.ExtensionFolder(ext.ID, created.ID))
	}
	if err := d.Store.Commit(); err != nil {
		return err
	}
	return wire.Reply(w, map[string]string{"id": created.ID})
}

func (d *spaceHandlers) spaceTree(
	w http.ResponseWriter,
	r *http.Request,
) error {
	if d.Behaviour.BadTree {
		http.Error(w, "broken", http.StatusInternalServerError)
		return nil
	}
	held, err := d.Store.State.Space(r.PathValue("id"))
	if err != nil {
		return err
	}
	return wire.Reply(w, map[string]any{"folders": held.Folders, "threads": held.Threads})
}

func (d *spaceHandlers) createFolder(
	w http.ResponseWriter,
	r *http.Request,
) error {
	held, err := d.Store.State.Space(r.PathValue("id"))
	if err != nil {
		return err
	}
	body, err := wire.Decode[struct {
		ID string `json:"id"`
	}](r)
	if err != nil {
		return err
	}
	held.Folders = append(held.Folders, model.Folder{ID: body.ID})
	if err = d.Store.Commit(); err != nil {
		return err
	}
	return wire.Ack(w)
}

func (d *spaceHandlers) deleteSpace(
	w http.ResponseWriter,
	r *http.Request,
) error {
	held, err := d.Store.State.Space(r.PathValue("id"))
	if err != nil {
		return err
	}
	if d.Behaviour.Torn {
		held.Threads, held.Records = nil, nil
		if err = d.Store.Commit(); err != nil {
			return err
		}
	}
	state := &d.Store.State
	state.Spaces = slices.DeleteFunc(state.Spaces, func(candidate *model.Space) bool { return candidate == held })
	if err = d.Store.Commit(); err != nil {
		return err
	}
	if d.Behaviour.Twice {
		if err = d.Store.Commit(); err != nil {
			return err
		}
	}
	return wire.Ack(w)
}
