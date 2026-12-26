package thread

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/chat"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/row"
)

type threadView struct {
	Threads Source
	Folders row.Folders
}

func (v threadView) List(key string) (
	ids []string,
	err error,
) {
	listed, err := v.Threads.List(key)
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
	thread chat.Thread,
	err error,
) {
	found, err := v.Threads.Get(id)
	if err != nil {
		return chat.Thread{}, err
	}
	thread = chat.Thread{ID: found.ID}
	if found.FolderID == nil {
		return thread, nil
	}
	listed, err := v.Folders.List(found.SpaceID)
	if err != nil {
		return chat.Thread{}, fmt.Errorf("schedule: list folders of %s: %w", found.SpaceID, err)
	}
	thread.Owned = nearestOwned(row.Tree(listed), *found.FolderID)
	return thread, nil
}

func nearestOwned(
	listed row.Tree,
	id string,
) string {
	visited := map[string]bool{}
	for current, found := listed.ByID(id); found && !visited[current.Spec.Key]; {
		if _, owned := owner.ParseKey(current.Spec.Key); owned {
			return current.Spec.Key
		}
		visited[current.Spec.Key] = true
		if current.Spec.Parent == nil {
			return ""
		}
		current, found = listed.ByKey(*current.Spec.Parent)
	}
	return ""
}

func New(
	threads Source,
	folders row.Folders,
) chat.Threads {
	return threadView{
		Threads: threads,
		Folders: folders,
	}
}
