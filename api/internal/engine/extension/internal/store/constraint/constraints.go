package constraint

import "context"

func (s *Store) Constraints(
	ctx context.Context,
	extension string,
	folder string,
) (
	rules []Rule,
	err error,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept, err := s.load(ctx, extension)
	if err != nil {
		return nil, err
	}
	return kept[folder], nil
}
