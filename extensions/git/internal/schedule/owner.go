package schedule

import "fmt"

type owner struct {
	folder Folder
	all    []Folder
}

func (s *Service) ownerOf(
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
	folder, listed := byKey(folders, info.Owned)
	ok = listed && (folder.Kind == KindRepo || folder.Kind == KindWorktree)
	return owner{folder: folder, all: folders}, ok, nil
}
