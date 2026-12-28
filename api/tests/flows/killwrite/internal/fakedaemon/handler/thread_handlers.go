package handler

import (
	"encoding/json"
	"net/http"
	"os"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/model"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/wire"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"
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
	providerHomeEnv   = "CLAUDE_CONFIG_DIR"
	gitOwner          = "git"
)

type threadHandlers struct{ *serving.Daemon }

func RegisterThread(
	mux *http.ServeMux,
	daemon *serving.Daemon,
) {
	d := &threadHandlers{daemon}
	mux.HandleFunc(routeThreads, d.Locked(d.listThreads))
	mux.HandleFunc(routeThreadCreate, d.Locked(d.createThread))
	mux.HandleFunc(routeThreadDelete, d.Locked(d.deleteThread))
	mux.HandleFunc(routeThreadMove, d.Locked(d.moveThread))
	mux.HandleFunc(routePrompt, d.Locked(d.prompt))
	mux.HandleFunc(routeAction, d.Locked(d.action))
}

func (d *threadHandlers) listThreads(
	w http.ResponseWriter,
	r *http.Request,
) error {
	held, err := d.Store.State.Space(r.PathValue("id"))
	if err != nil {
		return err
	}
	return wire.Reply(w, held.Records)
}

func (d *threadHandlers) createThread(
	w http.ResponseWriter,
	r *http.Request,
) error {
	held, err := d.Store.State.Space(r.PathValue("id"))
	if err != nil {
		return err
	}
	body, err := wire.Decode[struct {
		ID      string            `json:"id"`
		Folder  string            `json:"folder"`
		Footers []json.RawMessage `json:"footers"`
		Level   string            `json:"permissionLevel"`
	}](r)
	if err != nil {
		return err
	}
	if body.Level == world.UnknownLevel {
		return d.refuseThread(held, body.ID)
	}
	d.createIn(held, body.ID, body.Folder, body.Footers)
	if err = d.Store.Commit(); err != nil {
		return err
	}
	return wire.Ack(w)
}

func (d *threadHandlers) refuseThread(
	held *model.Space,
	id string,
) error {
	held.Refused = append(held.Refused, id)
	if err := d.Store.Commit(); err != nil {
		return err
	}
	return serving.ErrInvalid
}

func (d *threadHandlers) prompt(
	w http.ResponseWriter,
	r *http.Request,
) error {
	held, err := d.Store.State.Space(r.PathValue("id"))
	if err != nil {
		return err
	}
	if !d.reaches(held, r.PathValue("thread")) {
		return wire.Ack(w)
	}
	made := d.worktree()
	held.Folders = append(held.Folders, made)
	place(held, r.PathValue("thread"), made.ID)
	if err = d.Store.Commit(); err != nil {
		return err
	}
	return wire.Ack(w)
}

func (d *threadHandlers) reaches(
	held *model.Space,
	id string,
) bool {
	branched := slices.ContainsFunc(held.Threads, func(candidate model.Thread) bool {
		return candidate.Thread == id && strings.HasPrefix(candidate.Folder, worktreePrefix)
	})
	configured := os.Getenv(providerHomeEnv) != ""
	return configured && !branched && !d.Behaviour.Deaf
}

func (d *threadHandlers) createIn(
	held *model.Space,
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

func (d *threadHandlers) addThread(
	held *model.Space,
	id string,
	folder string,
) {
	phase := ""
	if d.Behaviour.Live {
		phase = phaseLive
	}
	held.Threads = append(held.Threads, model.Thread{Thread: id, Folder: folder})
	held.Records = append(held.Records, model.Record{ID: id, Phase: phase})
}

func (d *threadHandlers) branchThread(
	held *model.Space,
	id string,
) {
	made := d.worktree()
	held.Folders = append(held.Folders, made)
	if !d.Behaviour.NoThread {
		d.addThread(held, id, made.ID)
	}
}

func (d *threadHandlers) worktree() model.Folder {
	id := d.Store.State.Next(worktreePrefix)
	return model.Folder{ID: id, Owner: gitOwner, OwnerKey: id}
}

func (d *threadHandlers) deleteThread(
	w http.ResponseWriter,
	r *http.Request,
) error {
	held, err := d.Store.State.Space(r.PathValue("id"))
	if err != nil {
		return err
	}
	id := r.PathValue("thread")
	held.Threads = slices.DeleteFunc(held.Threads, func(candidate model.Thread) bool { return candidate.Thread == id })
	if d.Behaviour.Torn {
		if err = d.Store.Commit(); err != nil {
			return err
		}
	}
	held.Records = slices.DeleteFunc(held.Records, func(candidate model.Record) bool { return candidate.ID == id })
	if err = d.Store.Commit(); err != nil {
		return err
	}
	return wire.Reply(w, map[string][]string{"takenChatIds": {}})
}

func (d *threadHandlers) moveThread(
	w http.ResponseWriter,
	r *http.Request,
) error {
	held, err := d.Store.State.Space(r.PathValue("id"))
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
		held.Threads = slices.DeleteFunc(held.Threads, func(candidate model.Thread) bool { return candidate.Thread == id })
		if err = d.Store.Commit(); err != nil {
			return err
		}
		held.Threads = append(held.Threads, model.Thread{Thread: id, Folder: body.Parent})
	}
	place(held, id, body.Parent)
	if err = d.Store.Commit(); err != nil {
		return err
	}
	return wire.Ack(w)
}

func place(
	held *model.Space,
	id string,
	folder string,
) {
	for index := range held.Threads {
		if held.Threads[index].Thread == id {
			held.Threads[index].Folder = folder
		}
	}
}
