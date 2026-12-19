package command

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type IconPut struct {
	Space string
	Owner folder.Owner
	ID    string
	Image []byte
}

func (c IconPut) AggregateID() string {
	return c.Space
}

func (c IconPut) EventName() string {
	return "folder.icon-put." + c.Space
}

func (c IconPut) ShouldSnapshot() bool {
	return true
}

func (c IconPut) Validate(
	current *store.Aggregate,
) error {
	_, err := c.next(current)
	return err
}

func (c IconPut) EmitEvent(
	current *store.Aggregate,
) store.Aggregate {
	next, err := c.next(current)
	if err != nil {
		return unchanged(current, c.Space)
	}
	return next
}

func (c IconPut) next(
	current *store.Aggregate,
) (
	next store.Aggregate,
	err error,
) {
	aggregate, layout, err := load(current, c.Space)
	if err != nil {
		return store.Aggregate{}, err
	}
	updated, err := c.styled(layout)
	if err != nil {
		return store.Aggregate{}, fmt.Errorf("folder: put icon of %s: %w", c.ID, err)
	}
	return aggregate.WithTree(updated), nil
}

func (c IconPut) styled(
	layout tree.Tree,
) (
	updated tree.Tree,
	err error,
) {
	stored, err := ownedByID(layout, c.Owner, c.ID)
	if err != nil {
		return tree.Tree{}, err
	}
	if len(c.Image) == 0 {
		return tree.Tree{}, ErrEmptyImage
	}
	ref := IconRef(c.Image)
	if stored.Style.Icon == ref {
		return layout, nil
	}
	return restyled(layout, stored, ref)
}

func restyled(
	layout tree.Tree,
	stored folder.Folder,
	ref string,
) (
	updated tree.Tree,
	err error,
) {
	style := stored.Style
	style.Icon = ref
	updated, err = layout.Update(stored.ID, tree.Update{
		Rev:       stored.Rev,
		Parent:    stored.Parent,
		Path:      stored.Path,
		Style:     style,
		State:     stored.State,
		ForThread: stored.ForThread(),
	})
	if err != nil || !stored.Detached {
		return updated, err
	}
	return updated.Detach(stored.ID)
}
