package editing

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model/spaceargument"
	repospace "github.com/char2cs/crowbar/api/internal/app/repository/space"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type editService struct {
	editor repospace.Editor
}

func (s *editService) Rename(
	ctx context.Context,
	id string,
	name string,
) (
	space.Space,
	error,
) {
	if err := spaceargument.RequireID(id); err != nil {
		return space.Space{}, err
	}
	trimmed, err := spaceargument.RequireName(name)
	if err != nil {
		return space.Space{}, err
	}
	renamed, err := s.editor.Rename(ctx, id, trimmed)
	if err != nil {
		return space.Space{}, fmt.Errorf("usecase/space: rename %s: %w", id, err)
	}
	return renamed, nil
}

func (s *editService) Reorder(
	ctx context.Context,
	id string,
	order int,
) (
	space.Space,
	error,
) {
	if err := spaceargument.RequireID(id); err != nil {
		return space.Space{}, err
	}
	moved, err := s.editor.Reorder(ctx, id, order)
	if err != nil {
		return space.Space{}, fmt.Errorf("usecase/space: reorder %s: %w", id, err)
	}
	return moved, nil
}

func New(
	editor repospace.Editor,
) Editor {
	return &editService{editor: editor}
}
