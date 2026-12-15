package schedule

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

type threadView struct {
	threads Threads
	folders Folders
}

func (v threadView) List(key string) (
	ids []string,
	err error,
) {
	listed, err := v.threads.List(key)
	if err != nil {
		return nil, err
	}
	ids = make([]string, 0, len(listed))
	for _, found := range listed {
		ids = append(ids, found.ID)
	}
	return ids, nil
}

func (v threadView) Get(id string) (
	thread schedule.Thread,
	err error,
) {
	found, err := v.threads.Get(id)
	if err != nil {
		return schedule.Thread{}, err
	}
	thread = schedule.Thread{ID: found.ID}
	if found.FolderID == nil {
		return thread, nil
	}
	listed, err := v.folders.List(found.SpaceID)
	if err != nil {
		return schedule.Thread{}, fmt.Errorf("schedule: list folders of %s: %w", found.SpaceID, err)
	}
	thread.Owned = nearestOwned(listed, *found.FolderID)
	return thread, nil
}

func nearestOwned(
	listed []hostfolder.Folder,
	id string,
) string {
	visited := map[string]bool{}
	for current, found := byID(listed, id); found && !visited[current.Spec.Key]; {
		if _, owned := folder.ParseKey(current.Spec.Key); owned {
			return current.Spec.Key
		}
		visited[current.Spec.Key] = true
		if current.Spec.Parent == nil {
			return ""
		}
		current, found = byKey(listed, *current.Spec.Parent)
	}
	return ""
}

func byID(
	listed []hostfolder.Folder,
	id string,
) (
	found hostfolder.Folder,
	ok bool,
) {
	for _, candidate := range listed {
		if candidate.ID == id {
			return candidate, true
		}
	}
	return hostfolder.Folder{}, false
}

func byKey(
	listed []hostfolder.Folder,
	key string,
) (
	found hostfolder.Folder,
	ok bool,
) {
	for _, candidate := range listed {
		if candidate.Spec.Key == key {
			return candidate, true
		}
	}
	return hostfolder.Folder{}, false
}
