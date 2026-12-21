package icon

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model/spaceargument"
	repospace "github.com/char2cs/crowbar/api/internal/app/repository/space"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type iconService struct {
	icons repospace.Icons
}

func (s *iconService) SetImage(
	ctx context.Context,
	id string,
) (
	space.Space,
	error,
) {
	if err := spaceargument.RequireID(id); err != nil {
		return space.Space{}, err
	}
	changed, err := s.icons.SetImage(ctx, id)
	if err != nil {
		return space.Space{}, fmt.Errorf("usecase/space: set image %s: %w", id, err)
	}
	return changed, nil
}

func (s *iconService) SetEmoji(
	ctx context.Context,
	id string,
	emoji string,
) (
	space.Space,
	error,
) {
	if err := spaceargument.RequireID(id); err != nil {
		return space.Space{}, err
	}
	changed, err := s.icons.SetEmoji(ctx, id, emoji)
	if err != nil {
		return space.Space{}, fmt.Errorf("usecase/space: set emoji %s: %w", id, err)
	}
	return changed, nil
}

func (s *iconService) ClearIcon(
	ctx context.Context,
	id string,
) (
	space.Space,
	error,
) {
	if err := spaceargument.RequireID(id); err != nil {
		return space.Space{}, err
	}
	changed, err := s.icons.ClearIcon(ctx, id)
	if err != nil {
		return space.Space{}, fmt.Errorf("usecase/space: clear icon %s: %w", id, err)
	}
	return changed, nil
}

func New(
	icons repospace.Icons,
) Icon {
	return &iconService{icons: icons}
}
