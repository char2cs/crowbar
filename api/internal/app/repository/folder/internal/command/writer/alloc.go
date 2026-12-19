package writer

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/alloc"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/ignore"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func (w *Writer) Allocate(
	ctx context.Context,
	space string,
	extension string,
	hint string,
	key string,
) (
	path string,
	err error,
) {
	evt, err := w.send(ctx, alloc.AllocPath{Home: w.home, Space: space, Extension: extension, Hint: hint, Key: key})
	if err != nil {
		return "", err
	}
	allocations := evt.Aggregate.Allocations
	if len(allocations) == 0 {
		return "", fmt.Errorf("folder: allocate %q: %w", hint, alloc.ErrAllocationScope)
	}
	return allocations[len(allocations)-1].Path, nil
}

func (w *Writer) RegisterAllocation(
	ctx context.Context,
	space string,
	extension string,
	path string,
) error {
	_, err := w.send(ctx, alloc.AllocRegister{Space: space, Extension: extension, Path: path})
	return err
}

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
	_, err := w.send(ctx, alloc.ImportFolder{Folder: imported, Allocation: allocation})
	return err
}

func (w *Writer) SetIgnorePatterns(
	ctx context.Context,
	cmd ignore.IgnoreSet,
) (
	tree.Tree,
	error,
) {
	return w.tree(ctx, cmd)
}
