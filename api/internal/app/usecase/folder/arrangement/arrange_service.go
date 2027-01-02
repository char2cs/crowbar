package arrangement

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/model/folderargument"
)

type arrangeService struct {
	moves   Moves
	deletes Deletes
}

func (s *arrangeService) Move(
	ctx context.Context,
	in MoveInput,
) error {
	if err := folderargument.RequireSpaceAndID(in.Space, in.ID); err != nil {
		return err
	}
	if in.Index < 0 {
		return folderargument.ErrIndexInvalid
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

func (s *arrangeService) Delete(
	ctx context.Context,
	in DeleteInput,
) error {
	if err := folderargument.RequireSpaceAndID(in.Space, in.ID); err != nil {
		return err
	}
	if err := s.deletes.Folder(ctx, structure.DeleteRequest(in)); err != nil {
		return fmt.Errorf("folder: delete %s: %w", in.ID, err)
	}
	return nil
}

func New(
	moves Moves,
	deletes Deletes,
) Arranger {
	return &arrangeService{moves: moves, deletes: deletes}
}
