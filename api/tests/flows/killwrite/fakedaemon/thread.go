package fakedaemon

import (
	"net/http"
	"slices"
)

func (d *daemon) threadRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/spaces/{id}/threads", d.locked(func(w http.ResponseWriter, r *http.Request) {
		reply(w, d.space(r.PathValue("id")).Records)
	}))
	mux.HandleFunc("POST /v1/spaces/{id}/threads", d.locked(func(w http.ResponseWriter, r *http.Request) {
		body := decode(r)
		d.addThread(d.space(r.PathValue("id")), text(body, "id"), text(body, "folder"))
		d.commit()
		reply(w, map[string]bool{"ok": true})
	}))
	mux.HandleFunc("DELETE /v1/spaces/{id}/threads/{thread}", d.locked(d.deleteThread))
	mux.HandleFunc("PATCH /v1/spaces/{id}/threads/{thread}/placement", d.locked(d.moveThread))
	mux.HandleFunc("POST /v1/spaces/{id}/threads/{thread}/prompts", d.locked(func(w http.ResponseWriter, r *http.Request) {
		held := d.space(r.PathValue("id"))
		held.Folders = append(held.Folders, d.worktree())
		d.commit()
		reply(w, map[string]bool{"ok": true})
	}))
	mux.HandleFunc("POST /v1/ext/git/action", d.locked(d.action))
}

func (d *daemon) addThread(held *daemonSpace, id string, folder string) {
	phase := "dormant"
	if d.has("live") {
		phase = "live"
	}
	held.Threads = append(held.Threads, daemonThread{Thread: id, Folder: folder})
	held.Records = append(held.Records, daemonRecord{ID: id, Phase: phase})
}

func (d *daemon) worktree() daemonFolder {
	id := d.next("wt-")
	return daemonFolder{ID: id, Owner: "git", OwnerKey: id}
}

func (d *daemon) deleteThread(w http.ResponseWriter, r *http.Request) {
	held, id := d.space(r.PathValue("id")), r.PathValue("thread")
	held.Threads = slices.DeleteFunc(held.Threads, func(candidate daemonThread) bool { return candidate.Thread == id })
	if d.has("torn") {
		d.commit()
	}
	held.Records = slices.DeleteFunc(held.Records, func(candidate daemonRecord) bool { return candidate.ID == id })
	d.commit()
	reply(w, map[string][]string{"takenChatIds": {}})
}

func (d *daemon) moveThread(w http.ResponseWriter, r *http.Request) {
	held, id := d.space(r.PathValue("id")), r.PathValue("thread")
	target := text(decode(r), "parentId")
	if d.has("torn") {
		held.Threads = slices.DeleteFunc(held.Threads, func(candidate daemonThread) bool { return candidate.Thread == id })
		d.commit()
		held.Threads = append(held.Threads, daemonThread{Thread: id, Folder: target})
	}
	for index := range held.Threads {
		if held.Threads[index].Thread == id {
			held.Threads[index].Folder = target
		}
	}
	d.commit()
	reply(w, map[string]bool{"ok": true})
}
