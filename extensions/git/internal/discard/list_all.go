package discard

import "fmt"

func (s *Service) listAll(space string) (
	all []Folder,
	err error,
) {
	all, err = s.deps.Folders.List(space)
	if err != nil {
		return nil, fmt.Errorf("discard: list folders: %w", err)
	}
	return all, nil
}
