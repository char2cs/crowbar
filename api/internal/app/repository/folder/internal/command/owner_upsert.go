package command

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type OwnerUpsert struct {
	Space       string
	Owner       folder.Owner
	Key         string
	ID          string
	Spec        OwnerSpec
	ExpectedRev uint64
	Paths       OwnerAllowed
}

func (c OwnerUpsert) AggregateID() string {
	return c.Space
}

func (c OwnerUpsert) EventName() string {
	return "folder.owner-upserted." + c.Space
}

func (c OwnerUpsert) ShouldSnapshot() bool {
	return true
}

func (c OwnerUpsert) Validate(
	current *store.Aggregate,
) error {
	_, err := c.next(current)
	return err
}

func (c OwnerUpsert) EmitEvent(
	current *store.Aggregate,
) store.Aggregate {
	next, err := c.next(current)
	if err != nil {
		return unchanged(current, c.Space)
	}
	return next
}

func (c OwnerUpsert) next(
	current *store.Aggregate,
) (
	next store.Aggregate,
	err error,
) {
	aggregate, layout, err := load(current, c.Space)
	if err != nil {
		return store.Aggregate{}, err
	}
	spec, err := c.checked()
	if err != nil {
		return store.Aggregate{}, c.wrap(err)
	}
	written, err := c.write(layout, spec)
	if err != nil {
		return store.Aggregate{}, c.wrap(err)
	}
	return aggregate.WithTree(written), nil
}

func (c OwnerUpsert) write(
	layout tree.Tree,
	spec OwnerSpec,
) (
	written tree.Tree,
	err error,
) {
	stored, found := findOwned(layout, c.Owner, c.Key)
	if found {
		return c.update(layout, stored, spec)
	}
	return c.create(layout, spec)
}

func (c OwnerUpsert) wrap(
	err error,
) error {
	return fmt.Errorf("folder: upsert %s: %w", c.Key, err)
}

func (c OwnerUpsert) checked() (
	spec OwnerSpec,
	err error,
) {
	if c.Owner.IsUser() {
		return OwnerSpec{}, ErrUserOwner
	}
	spec = c.Spec
	if spec.State, err = normalized(spec.State); err != nil {
		return OwnerSpec{}, err
	}
	return spec, nil
}

func (c OwnerUpsert) create(
	layout tree.Tree,
	spec OwnerSpec,
) (
	created tree.Tree,
	err error,
) {
	if c.ExpectedRev != 0 {
		return tree.Tree{}, ErrStale
	}
	if err = c.checkPath(spec.Path, ""); err != nil {
		return tree.Tree{}, err
	}
	made, err := folder.New(c.ID, c.Space, c.Owner, c.Key)
	if err != nil {
		return tree.Tree{}, err
	}
	made.Parent = spec.Parent
	made.Path = spec.Path
	made.Style = spec.Style
	made.State = spec.State
	made = folder.Restore(made, c.Owner, spec.ForThread)
	return layout.InsertFolder(made, len(layout.Children(spec.Parent)))
}

func (c OwnerUpsert) update(
	layout tree.Tree,
	stored folder.Folder,
	spec OwnerSpec,
) (
	updated tree.Tree,
	err error,
) {
	if c.ExpectedRev != 0 && c.ExpectedRev != stored.Rev {
		return tree.Tree{}, ErrStale
	}
	if err = c.checkPath(spec.Path, stored.Path); err != nil {
		return tree.Tree{}, err
	}
	update := tree.Update{
		Rev:       stored.Rev,
		Parent:    keptPlacement(layout, stored, spec.Parent),
		Path:      spec.Path,
		Style:     spec.Style,
		State:     spec.State,
		ForThread: spec.ForThread,
	}
	if sameAs(stored, update) {
		return layout, nil
	}
	return layout.Update(stored.ID, update)
}

func (c OwnerUpsert) checkPath(
	path string,
	held string,
) error {
	if path == "" || path == held {
		return nil
	}
	if c.Paths == nil || !c.Paths.Allows(path) {
		return ErrPathOutside
	}
	return nil
}

func sameAs(
	stored folder.Folder,
	update tree.Update,
) bool {
	keepsForThread := update.ForThread == "" || update.ForThread == stored.ForThread()
	return !stored.Detached &&
		keepsForThread &&
		stored.Parent == update.Parent &&
		stored.Path == update.Path &&
		stored.Style == update.Style &&
		stored.State == update.State
}
