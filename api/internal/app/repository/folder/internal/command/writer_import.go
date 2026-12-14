package command

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func (w *Writer) Import(
	ctx context.Context,
	imported folder.Folder,
	allocation string,
	image []byte,
) error {
	if len(image) > 0 {
		ref, err := w.StoreIcon(image)
		if err != nil {
			return fmt.Errorf("folder: import %s: %w", imported.ID, err)
		}
		imported.Style.Icon = ref
	}
	_, err := w.send(ctx, ImportFolder{Folder: imported, Allocation: allocation})
	return err
}
