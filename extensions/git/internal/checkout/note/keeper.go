package note

import (
	"fmt"
	"slices"
)

type Keeper struct {
	book      Book
	worktrees Remover
}

func NewKeeper(
	book Book,
	worktrees Remover,
) *Keeper {
	return &Keeper{book: book, worktrees: worktrees}
}

func (k *Keeper) Held(
	space string,
	root string,
) (
	held []Note,
	err error,
) {
	all, err := k.book.List(space)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(all, func(kept Note) bool {
		return !kept.Detached || kept.Root != root
	}), nil
}

func (k *Keeper) Drop(
	space string,
	held Note,
) error {
	if err := k.worktrees.ForceRemove(held.Root, held.Path); err != nil {
		return fmt.Errorf("note: remove %s: %w", held.Path, err)
	}
	return k.book.Delete(space, held.Path)
}

func (k *Keeper) Forget(
	space string,
	path string,
) error {
	_, found, err := k.book.Find(space, path)
	if err != nil {
		return err
	}
	if !found {
		return nil
	}
	return k.book.Delete(space, path)
}
