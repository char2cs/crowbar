package fakedaemon

import (
	"encoding/json"
	"net/http"
	"slices"
)

const (
	routeThreads      = "GET /v1/spaces/{id}/threads"
	routeThreadCreate = "POST /v1/spaces/{id}/threads"
	routeThreadDelete = "DELETE /v1/spaces/{id}/threads/{thread}"
	routeThreadMove   = "PATCH /v1/spaces/{id}/threads/{thread}/placement"
	routePrompt       = "POST /v1/spaces/{id}/threads/{thread}/prompts"
	routeAction       = "POST /v1/ext/{ext}/action"
	threadPrefix      = "th-"
	worktreePrefix    = "wt-"
	phaseLive         = "live"
	gitOwner          = "git"
)

func (d *fakeDaemon) threadRoutes(
	mux *http.ServeMux,
) {
	mux.HandleFunc(routeThreads, d.locked(d.listThreads))
	mux.HandleFunc(routeThreadCreate, d.locked(d.createThread))
	mux.HandleFunc(routeThreadDelete, d.locked(d.deleteThread))
	mux.HandleFunc(routeThreadMove, d.locked(d.moveThread))
	mux.HandleFunc(routePrompt, d.locked(d.prompt))
	mux.HandleFunc(routeAction, d.locked(d.action))
}

func (d *fakeDaemon) listThreads(
	w http.ResponseWriter,
	r *http.Request,
) error {
	held, err := d.store.state.space(r.PathValue("id"))
	if err != nil {
		return err
	}
	return reply(w, held.Records)
}

func (d *fakeDaemon) createThread(
	w http.ResponseWriter,
	r *http.Request,
) error {
	held, err := d.store.state.space(r.PathValue("id"))
	if err != nil {
		return err
	}
	body, err := decode[struct {
		ID      string            `json:"id"`
		Folder  string            `json:"folder"`
		Footers []json.RawMessage `json:"footers"`
	}](r)
	if err != nil {
		return err
	}
	d.createIn(held, body.ID, body.Folder, body.Footers)
	if err = d.store.commit(); err != nil {
		return err
	}
	return ack(w)
}

func (d *fakeDaemon) prompt(
	w http.ResponseWriter,
	r *http.Request,
) error {
	held, err := d.store.state.space(r.PathValue("id"))
	if err != nil {
		return err
	}
	held.Folders = append(held.Folders, d.worktree())
	if err = d.store.commit(); err != nil {
		return err
	}
	return ack(w)
}

func (d *fakeDaemon) createIn(
	held *fakeSpace,
	id string,
	folder string,
	footers []json.RawMessage,
) {
	if len(footers) > 0 {
		d.branchThread(held, id)
		return
	}
	d.addThread(held, id, folder)
}

func (d *fakeDaemon) addThread(
	held *fakeSpace,
	id string,
	folder string,
) {
	phase := ""
	if d.behaviour.Live {
		phase = phaseLive
	}
	held.Threads = append(held.Threads, fakeThread{Thread: id, Folder: folder})
	held.Records = append(held.Records, fakeRecord{ID: id, Phase: phase})
}

func (d *fakeDaemon) branchThread(
	held *fakeSpace,
	id string,
) {
	made := d.worktree()
	held.Folders = append(held.Folders, made)
	if !d.behaviour.NoThread {
		d.addThread(held, id, made.ID)
	}
}

func (d *fakeDaemon) worktree() fakeFolder {
	id := d.store.state.next(worktreePrefix)
	return fakeFolder{ID: id, Owner: gitOwner, OwnerKey: id}
}

func (d *fakeDaemon) deleteThread(
	w http.ResponseWriter,
	r *http.Request,
) error {
	held, err := d.store.state.space(r.PathValue("id"))
	if err != nil {
		return err
	}
	id := r.PathValue("thread")
	held.Threads = slices.DeleteFunc(held.Threads, func(candidate fakeThread) bool { return candidate.Thread == id })
	if d.behaviour.Torn {
		if err = d.store.commit(); err != nil {
			return err
		}
	}
	held.Records = slices.DeleteFunc(held.Records, func(candidate fakeRecord) bool { return candidate.ID == id })
	if err = d.store.commit(); err != nil {
		return err
	}
	return reply(w, map[string][]string{"takenChatIds": {}})
}

func (d *fakeDaemon) moveThread(
	w http.ResponseWriter,
	r *http.Request,
) error {
	held, err := d.store.state.space(r.PathValue("id"))
	if err != nil {
		return err
	}
	body, err := decode[struct {
		Parent string `json:"parentId"`
	}](r)
	if err != nil {
		return err
	}
	id := r.PathValue("thread")
	if d.behaviour.Torn {
		held.Threads = slices.DeleteFunc(held.Threads, func(candidate fakeThread) bool { return candidate.Thread == id })
		if err = d.store.commit(); err != nil {
			return err
		}
		held.Threads = append(held.Threads, fakeThread{Thread: id, Folder: body.Parent})
	}
	for index := range held.Threads {
		if held.Threads[index].Thread == id {
			held.Threads[index].Folder = body.Parent
		}
	}
	if err = d.store.commit(); err != nil {
		return err
	}
	return ack(w)
}
