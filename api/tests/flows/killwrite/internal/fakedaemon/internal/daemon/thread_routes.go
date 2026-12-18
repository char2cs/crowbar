package daemon

import (
	"encoding/json"
	"net/http"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/internal/wire"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/internal/world"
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

func (d *FakeDaemon) threadRoutes(
	mux *http.ServeMux,
) {
	mux.HandleFunc(routeThreads, d.locked(d.listThreads))
	mux.HandleFunc(routeThreadCreate, d.locked(d.createThread))
	mux.HandleFunc(routeThreadDelete, d.locked(d.deleteThread))
	mux.HandleFunc(routeThreadMove, d.locked(d.moveThread))
	mux.HandleFunc(routePrompt, d.locked(d.prompt))
	mux.HandleFunc(routeAction, d.locked(d.action))
}

func (d *FakeDaemon) listThreads(
	w http.ResponseWriter,
	r *http.Request,
) error {
	held, err := d.Store.state.Space(r.PathValue("id"))
	if err != nil {
		return err
	}
	return wire.Reply(w, held.Records)
}

func (d *FakeDaemon) createThread(
	w http.ResponseWriter,
	r *http.Request,
) error {
	held, err := d.Store.state.Space(r.PathValue("id"))
	if err != nil {
		return err
	}
	body, err := wire.Decode[struct {
		ID      string            `json:"id"`
		Folder  string            `json:"folder"`
		Footers []json.RawMessage `json:"footers"`
	}](r)
	if err != nil {
		return err
	}
	d.createIn(held, body.ID, body.Folder, body.Footers)
	if err = d.Store.commit(); err != nil {
		return err
	}
	return wire.Ack(w)
}

func (d *FakeDaemon) prompt(
	w http.ResponseWriter,
	r *http.Request,
) error {
	held, err := d.Store.state.Space(r.PathValue("id"))
	if err != nil {
		return err
	}
	held.Folders = append(held.Folders, d.worktree())
	if err = d.Store.commit(); err != nil {
		return err
	}
	return wire.Ack(w)
}

func (d *FakeDaemon) createIn(
	held *world.FakeSpace,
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

func (d *FakeDaemon) addThread(
	held *world.FakeSpace,
	id string,
	folder string,
) {
	phase := ""
	if d.Behaviour.Live {
		phase = phaseLive
	}
	held.Threads = append(held.Threads, world.FakeThread{Thread: id, Folder: folder})
	held.Records = append(held.Records, world.FakeRecord{ID: id, Phase: phase})
}

func (d *FakeDaemon) branchThread(
	held *world.FakeSpace,
	id string,
) {
	made := d.worktree()
	held.Folders = append(held.Folders, made)
	if !d.Behaviour.NoThread {
		d.addThread(held, id, made.ID)
	}
}

func (d *FakeDaemon) worktree() world.FakeFolder {
	id := d.Store.state.Next(worktreePrefix)
	return world.FakeFolder{ID: id, Owner: gitOwner, OwnerKey: id}
}

func (d *FakeDaemon) deleteThread(
	w http.ResponseWriter,
	r *http.Request,
) error {
	held, err := d.Store.state.Space(r.PathValue("id"))
	if err != nil {
		return err
	}
	id := r.PathValue("thread")
	held.Threads = slices.DeleteFunc(held.Threads, func(candidate world.FakeThread) bool { return candidate.Thread == id })
	if d.Behaviour.Torn {
		if err = d.Store.commit(); err != nil {
			return err
		}
	}
	held.Records = slices.DeleteFunc(held.Records, func(candidate world.FakeRecord) bool { return candidate.ID == id })
	if err = d.Store.commit(); err != nil {
		return err
	}
	return wire.Reply(w, map[string][]string{"takenChatIds": {}})
}

func (d *FakeDaemon) moveThread(
	w http.ResponseWriter,
	r *http.Request,
) error {
	held, err := d.Store.state.Space(r.PathValue("id"))
	if err != nil {
		return err
	}
	body, err := wire.Decode[struct {
		Parent string `json:"parentId"`
	}](r)
	if err != nil {
		return err
	}
	id := r.PathValue("thread")
	if d.Behaviour.Torn {
		held.Threads = slices.DeleteFunc(held.Threads, func(candidate world.FakeThread) bool { return candidate.Thread == id })
		if err = d.Store.commit(); err != nil {
			return err
		}
		held.Threads = append(held.Threads, world.FakeThread{Thread: id, Folder: body.Parent})
	}
	for index := range held.Threads {
		if held.Threads[index].Thread == id {
			held.Threads[index].Folder = body.Parent
		}
	}
	if err = d.Store.commit(); err != nil {
		return err
	}
	return wire.Ack(w)
}
