package arrangement

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/model/folderargument"
)

type arrangeService struct {
	moves   Moves
	orders  Orders
	deletes Deletes
}

func (s *arrangeService) Move(
	ctx context.Context,
	in MoveInput,
) error {
	if err := checkPosition(in.Space, in.ID, in.Index); err != nil {
		return err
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

func (s *arrangeService) Reorder(
	ctx context.Context,
	in ReorderInput,
) error {
	if err := checkPosition(in.Space, in.ID, in.Index); err != nil {
		return err
	}
	_, err := s.orders.ReorderFolder(ctx, structure.ReorderFolderRequest{Space: in.Space, ID: in.ID, Index: in.Index})
	if err != nil {
		return fmt.Errorf("folder: reorder %s: %w", in.ID, err)
	}
	return nil
}

func checkPosition(
	space string,
	id string,
	index int,
) error {
	if err := folderargument.RequireSpaceAndID(space, id); err != nil {
		return err
	}
	if index < 0 {
		return folderargument.ErrIndexInvalid
	}
	return nil
}

func (s *arrangeService) Delete(
	ctx context.Context,
	space string,
	id string,
) error {
	if err := folderargument.RequireSpaceAndID(space, id); err != nil {
		return err
	}
	if err := s.deletes.Folder(ctx, space, id); err != nil {
		return fmt.Errorf("folder: delete %s: %w", id, err)
	}
	return nil
}

func New(
	moves Moves,
	orders Orders,
	deletes Deletes,
) Arranger {
	return &arrangeService{moves: moves, orders: orders, deletes: deletes}
}
