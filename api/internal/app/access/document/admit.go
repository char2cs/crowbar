package document

import "context"

func (s *Service) Admit(
	ctx context.Context,
	path string,
) error {
	_, err := s.Host(path, TransportOf(ctx))
	return err
}
