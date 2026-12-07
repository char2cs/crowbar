package constraint

import "context"

func (s *Store) Clear(
	ctx context.Context,
	extension string,
	folder string,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept, err := s.load(ctx, extension)
	if err != nil {
		return err
	}
	delete(kept, folder)
	return s.store(ctx, extension, kept)
}
