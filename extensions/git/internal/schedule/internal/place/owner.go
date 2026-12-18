package place

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/row"
)

type owner struct {
	folder row.Folder
	all    []row.Folder
}

func (s *Placer) ownerOf(
	space string,
	thread string,
) (
	found owner,
	ok bool,
	err error,
) {
	info, err := s.deps.Threads.Get(thread)
	if err != nil {
		return owner{}, false, fmt.Errorf("schedule: get thread %s: %w", thread, err)
	}
	folders, err := s.deps.Folders.List(space)
	if err != nil {
		return owner{}, false, fmt.Errorf("schedule: list folders: %w", err)
	}
	folder, listed := pull.ByKey(folders, info.Owned)
	ok = listed && (folder.Kind == row.KindRepo || folder.Kind == row.KindWorktree)
	return owner{folder: folder, all: folders}, ok, nil
}
