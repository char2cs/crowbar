package discard

import "fmt"

func (s *Service) removeRepo(
	space string,
	repo Folder,
	tds []teardown,
) error {
	for _, td := range tds {
		if err := s.tearDown(space, td); err != nil {
			return err
		}
	}
	if err := s.deleteThreads(repo.Key); err != nil {
		return err
	}
	if err := s.deps.Folders.Remove(space, repo.Key); err != nil {
		return fmt.Errorf("discard: remove %s: %w", repo.Key, err)
	}
	return nil
}
