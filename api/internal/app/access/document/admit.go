package document

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/documentview"
)

func (s *Service) Admit(
	ctx context.Context,
	path string,
) error {
	_, err := s.Host(path, documentview.TransportOf(ctx))
	return err
}
