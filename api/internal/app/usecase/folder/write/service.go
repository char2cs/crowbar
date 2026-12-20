package write

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/model/folderargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/icon"
)

type writeService struct {
	creates Creates
	renames Renames
	icons   icon.IconChanger
}

func (s *writeService) Create(
	ctx context.Context,
	in CreateInput,
) (
	created model.FolderView,
	err error,
) {
	label, err := folderargument.CleanLabel(in.Label)
	if err != nil {
		return model.FolderView{}, err
	}
	if err = folderargument.RequireSpaceAndIndex(in.Space, in.Index); err != nil {
		return model.FolderView{}, err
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
		return model.FolderView{}, fmt.Errorf("folder: create %s: %w", id, err)
	}
	stored, found := tree.Folder(id)
	if !found {
		return model.FolderView{}, fmt.Errorf("folder: create %s: missing after create", id)
	}
	return model.FolderViewOf(stored, model.FolderFacts{}), nil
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

func (s *writeService) ChangeIcon(
	ctx context.Context,
	space string,
	id string,
	choice icon.IconChoice,
) error {
	return s.icons.ChangeIcon(ctx, space, id, choice)
}
