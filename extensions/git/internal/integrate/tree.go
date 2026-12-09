package integrate

import "fmt"

type tree []Folder

func (t tree) find(key string) (
	folder Folder,
	found bool,
) {
	for _, candidate := range t {
		if candidate.Key == key {
			return candidate, true
		}
	}
	return Folder{}, false
}

func (t tree) ownedParent(folder Folder) (
	parent Folder,
	found bool,
) {
	visited := map[string]bool{folder.Key: true}
	key := folder.Parent
	for key != "" && !visited[key] {
		visited[key] = true
		candidate, present := t.find(key)
		if !present {
			return Folder{}, false
		}
		if candidate.Kind != KindUser {
			return candidate, true
		}
		key = candidate.Parent
	}
	return Folder{}, false
}

func (t tree) hasOwnedChild(key string) bool {
	for _, candidate := range t {
		if candidate.Kind == KindUser {
			continue
		}
		parent, found := t.ownedParent(candidate)
		if found && parent.Key == key {
			return true
		}
	}
	return false
}

func (t tree) descends(
	key string,
	ancestor string,
) bool {
	visited := map[string]bool{}
	for key != "" && !visited[key] {
		visited[key] = true
		folder, found := t.find(key)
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

func (s *Service) tree(space string) (
	folders tree,
	err error,
) {
	listed, err := s.deps.Folders.List(space)
	if err != nil {
		return nil, fmt.Errorf("integrate: list folders: %w", err)
	}
	return tree(listed), nil
}
