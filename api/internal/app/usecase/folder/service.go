package folder

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/model"
)

type service struct {
	reads          Reads
	creates        Creates
	renames        Renames
	moves          Moves
	deletes        Deletes
	iconFolders    IconFolders
	iconExtensions IconExtensions
}

func (s *service) Tree(
	ctx context.Context,
	space string,
) (
	snapshot Snapshot,
	err error,
) {
	if space == "" {
		return Snapshot{}, ErrSpaceRequired
	}
	read, err := s.reads.Tree(ctx, space)
	if err != nil {
		return Snapshot{}, fmt.Errorf("folder: tree %s: %w", space, err)
	}
	return snapshotOf(read), nil
}

func (s *service) Create(
	ctx context.Context,
	in CreateInput,
) (
	created model.FolderView,
	err error,
) {
	label, err := cleanLabel(in.Label)
	if err != nil {
		return model.FolderView{}, err
	}
	if err = requireSpaceAndIndex(in.Space, in.Index); err != nil {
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

func (s *service) Rename(
	ctx context.Context,
	space string,
	id string,
	label string,
) error {
	clean, err := cleanLabel(label)
	if err != nil {
		return err
	}
	if err = requireSpaceAndID(space, id); err != nil {
		return err
	}
	if err = s.renames.Rename(ctx, space, id, clean); err != nil {
		return fmt.Errorf("folder: rename %s: %w", id, err)
	}
	return nil
}

func (s *service) Move(
	ctx context.Context,
	in MoveInput,
) error {
	if err := requireSpaceAndID(in.Space, in.ID); err != nil {
		return err
	}
	if in.Index < 0 {
		return ErrIndexInvalid
	}
	_, err := s.moves.MoveFolder(ctx, structure.MoveFolderRequest{
		Space:  in.Space,
		ID:     in.ID,
		Parent: in.Parent,
		Index:  in.Index,
	})
	if err != nil {
		return fmt.Errorf("folder: move %s: %w", in.ID, err)
	}
	return nil
}

func (s *service) Delete(
	ctx context.Context,
	space string,
	id string,
) error {
	if err := requireSpaceAndID(space, id); err != nil {
		return err
	}
	if err := s.deletes.Folder(ctx, space, id); err != nil {
		return fmt.Errorf("folder: delete %s: %w", id, err)
	}
	return nil
}

func cleanLabel(
	label string,
) (
	clean string,
	err error,
) {
	clean = strings.TrimSpace(label)
	if clean == "" {
		return "", ErrLabelRequired
	}
	return clean, nil
}

func requireSpaceAndID(
	space string,
	id string,
) error {
	if space == "" {
		return ErrSpaceRequired
	}
	if id == "" {
		return ErrIDRequired
	}
	return nil
}

func requireSpaceAndIndex(
	space string,
	index int,
) error {
	if space == "" {
		return ErrSpaceRequired
	}
	if index < 0 {
		return ErrIndexInvalid
	}
	return nil
}
