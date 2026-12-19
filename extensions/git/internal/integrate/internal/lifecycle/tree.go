package lifecycle

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
)

type Tree []kind.Folder

func (t Tree) Find(key string) (
	folder kind.Folder,
	found bool,
) {
	for _, candidate := range t {
		if candidate.Key == key {
			return candidate, true
		}
	}
	return kind.Folder{}, false
}

func (t Tree) OwnedParent(folder kind.Folder) (
	parent kind.Folder,
	found bool,
) {
	visited := map[string]bool{folder.Key: true}
	key := folder.Parent
	for key != "" && !visited[key] {
		visited[key] = true
		candidate, present := t.Find(key)
		if !present {
			return kind.Folder{}, false
		}
		if candidate.Kind != kind.User {
			return candidate, true
		}
		key = candidate.Parent
	}
	return kind.Folder{}, false
}

func (t Tree) HasOwnedChild(key string) bool {
	for _, candidate := range t {
		if candidate.Kind == kind.User {
			continue
		}
		parent, found := t.OwnedParent(candidate)
		if found && parent.Key == key {
			return true
		}
	}
	return false
}

func (t Tree) Descends(
	key string,
	ancestor string,
) bool {
	visited := map[string]bool{}
	for key != "" && !visited[key] {
		visited[key] = true
		folder, found := t.Find(key)
		if !found {
			return false
		}
		if folder.Parent == ancestor {
			return true
		}
		key = folder.Parent
	}
	return false
}

func (s *Session) Tree(space string) (
	folders Tree,
	err error,
) {
	listed, err := s.deps.Folders.List(space)
	if err != nil {
		return nil, fmt.Errorf("integrate: list folders: %w", err)
	}
	return Tree(listed), nil
}
