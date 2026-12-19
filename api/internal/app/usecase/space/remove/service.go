package remove

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/usecase/space/internal/argument"
)

type removeService struct {
	deleter Deleter
}

func (s *removeService) Delete(
	ctx context.Context,
	id string,
) error {
	if err := argument.RequireID(id); err != nil {
		return err
	}
	if err := s.deleter.Delete(ctx, id); err != nil {
		return fmt.Errorf("usecase/space: delete %s: %w", id, err)
	}
	return nil
}
