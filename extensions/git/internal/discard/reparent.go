package discard

import "fmt"

func (s *Service) reparentSurvivors(
	space string,
	p plan,
) error {
	doomed := map[string]Folder{}
	for _, folder := range p.doomed {
		doomed[folder.Key] = folder
	}
	for _, survivor := range p.survivors {
		if _, hit := doomed[survivor.Parent]; !hit {
			continue
		}
		parent := nearestKept(doomed, survivor.Parent)
		if err := s.deps.Folders.Reparent(space, survivor.Key, parent); err != nil {
			return fmt.Errorf("discard: reparent %s: %w", survivor.Key, err)
		}
	}
	return nil
}

func nearestKept(
	doomed map[string]Folder,
	parent string,
) string {
	for {
		folder, gone := doomed[parent]
		if !gone {
			return parent
		}
		parent = folder.Parent
	}
}
