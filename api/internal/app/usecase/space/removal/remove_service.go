package removal

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model/spaceargument"
)

type removeService struct {
	deleter Deleter
}

func (s *removeService) Delete(
	ctx context.Context,
	id string,
) error {
	if err := spaceargument.RequireID(id); err != nil {
		return err
	}
	if err := s.deleter.Delete(ctx, id); err != nil {
		return fmt.Errorf("usecase/space: delete %s: %w", id, err)
	}
	return nil
}

func New(
	deleter Deleter,
) Remover {
	return &removeService{deleter: deleter}
}
