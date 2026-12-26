package writing

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/model/folderargument"
	"github.com/char2cs/crowbar/api/internal/app/model/folderview"
)

type writeService struct {
	creates Creates
	renames Renames
}

func (s *writeService) Create(
	ctx context.Context,
	in CreateInput,
) (
	created folderview.View,
	err error,
) {
	label, err := folderargument.CleanLabel(in.Label)
	if err != nil {
		return folderview.View{}, err
	}
	if err = folderargument.RequireSpaceAndIndex(in.Space, in.Index); err != nil {
		return folderview.View{}, err
	}
	id := in.ID
	if id == "" {
		id = uuid.NewString()
	}
	tree, err := s.creates.Create(ctx, structure.CreateRequest{
		Space:  in.Space,
		ID:     id,
		Parent: in.Parent,
		Label:  label,
		Index:  in.Index,
	})
	if err != nil {
		return folderview.View{}, fmt.Errorf("folder: create %s: %w", id, err)
	}
	stored, found := tree.Folder(id)
	if !found {
		return folderview.View{}, fmt.Errorf("folder: create %s: missing after create", id)
	}
	return folderview.ViewOf(stored, folderview.Facts{}), nil
}

func (s *writeService) Rename(
	ctx context.Context,
	space string,
	id string,
	label string,
) error {
	clean, err := folderargument.CleanLabel(label)
	if err != nil {
		return err
	}
	if err = folderargument.RequireSpaceAndID(space, id); err != nil {
		return err
	}
	if err = s.renames.Rename(ctx, space, id, clean); err != nil {
		return fmt.Errorf("folder: rename %s: %w", id, err)
	}
	return nil
}

func New(
	creates Creates,
	renames Renames,
) Writer {
	return &writeService{creates: creates, renames: renames}
}
