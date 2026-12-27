package seat

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/chat"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

type lookup struct {
	threads chat.Threads
	folders row.Folders
}

func New(
	threads chat.Threads,
	folders row.Folders,
) Finder {
	return lookup{threads: threads, folders: folders}
}

func (l lookup) Of(
	space string,
	thread string,
) (
	folder row.Folder,
	found bool,
	err error,
) {
	info, err := l.threads.Get(thread)
	if err != nil {
		return row.Folder{}, false, fmt.Errorf("schedule: get thread %s: %w", thread, err)
	}
	folders, err := l.folders.Outline(space)
	if err != nil {
		return row.Folder{}, false, fmt.Errorf("schedule: list folders: %w", err)
	}
	folder, listed := row.ByKey(folders, info.Owned)
	return folder, listed && folder.Kind != "", nil
}
