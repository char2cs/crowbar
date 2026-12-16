package fakedaemon

import (
	"net/http"
	"slices"
)

func (d *daemon) action(w http.ResponseWriter, r *http.Request) {
	if d.has("refuse") {
		http.Error(w, "refused", http.StatusConflict)
		return
	}
	body := decode(r)
	held := d.space(text(body, "spaceId"))
	folder := text(body, "folderId")
	switch text(body, "id") {
	case "git.add-repo":
		if !d.has("norepo") {
			held.Folders = append(held.Folders, daemonFolder{ID: "repo", Owner: "git", OwnerKey: "repo"})
		}
	case "git.new-thread":
		made := d.worktree()
		held.Folders = append(held.Folders, made)
		if !d.has("nothread") {
			d.addThread(held, d.next("th-"), made.ID)
		}
	case "git.remove-done":
		d.dropFolders(held, func(candidate daemonFolder) bool { return candidate.Owner == "git" })
	case "git.discard-done":
		d.dropFolders(held, func(candidate daemonFolder) bool { return candidate.ID == folder })
	}
	d.commit()
	reply(w, map[string]bool{"ok": true})
}

func (d *daemon) dropFolders(held *daemonSpace, gone func(daemonFolder) bool) {
	dropped := map[string]bool{}
	for _, candidate := range held.Folders {
		dropped[candidate.ID] = gone(candidate)
	}
	held.Folders = slices.DeleteFunc(held.Folders, func(candidate daemonFolder) bool { return dropped[candidate.ID] })
	kept := held.Threads[:0]
	for _, placed := range held.Threads {
		if dropped[placed.Folder] {
			held.Records = slices.DeleteFunc(held.Records, func(candidate daemonRecord) bool { return candidate.ID == placed.Thread })
			continue
		}
		kept = append(kept, placed)
	}
	held.Threads = kept
}
