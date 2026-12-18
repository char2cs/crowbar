package command

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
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
	current *ledger.Aggregate,
) error {
	_, err := c.next(current)
	return err
}

func (c OwnerUpsert) EmitEvent(
	current *ledger.Aggregate,
) ledger.Aggregate {
	next, err := c.next(current)
	if err != nil {
		return unchanged(current, c.Space)
	}
	return next
}

func (c OwnerUpsert) next(
	current *ledger.Aggregate,
) (
	next ledger.Aggregate,
	err error,
) {
	aggregate, tree, err := load(current, c.Space)
	if err != nil {
		return ledger.Aggregate{}, err
	}
	spec, err := c.checked()
	if err != nil {
		return ledger.Aggregate{}, c.wrap(err)
	}
	written, err := c.write(tree, spec)
	if err != nil {
		return ledger.Aggregate{}, c.wrap(err)
	}
	return aggregate.WithTree(written), nil
}

func (c OwnerUpsert) write(
	tree folder.Tree,
	spec OwnerSpec,
) (
	written folder.Tree,
	err error,
) {
	stored, found := findOwned(tree, c.Owner, c.Key)
	if found {
		return c.update(tree, stored, spec)
	}
	return c.create(tree, spec)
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
	tree folder.Tree,
	spec OwnerSpec,
) (
	created folder.Tree,
	err error,
) {
	if c.ExpectedRev != 0 {
		return folder.Tree{}, ErrStale
	}
	if err = c.checkPath(spec.Path, ""); err != nil {
		return folder.Tree{}, err
	}
	made, err := folder.New(c.ID, c.Space, c.Owner, c.Key)
	if err != nil {
		return folder.Tree{}, err
	}
	made.Parent = spec.Parent
	made.Path = spec.Path
	made.Style = spec.Style
	made.State = spec.State
	made = folder.Restore(made, c.Owner, spec.ForThread)
	return tree.InsertFolder(made, len(tree.Children(spec.Parent)))
}

func (c OwnerUpsert) update(
	tree folder.Tree,
	stored folder.Folder,
	spec OwnerSpec,
) (
	updated folder.Tree,
	err error,
) {
	if c.ExpectedRev != 0 && c.ExpectedRev != stored.Rev {
		return folder.Tree{}, ErrStale
	}
	if err = c.checkPath(spec.Path, stored.Path); err != nil {
		return folder.Tree{}, err
	}
	update := folder.Update{
		Rev:       stored.Rev,
		Parent:    keptPlacement(tree, stored, spec.Parent),
		Path:      spec.Path,
		Style:     spec.Style,
		State:     spec.State,
		ForThread: spec.ForThread,
	}
	if sameAs(stored, update) {
		return tree, nil
	}
	return tree.Update(stored.ID, update)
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
	update folder.Update,
) bool {
	keepsForThread := update.ForThread == "" || update.ForThread == stored.ForThread()
	return !stored.Detached &&
		keepsForThread &&
		stored.Parent == update.Parent &&
		stored.Path == update.Path &&
		stored.Style == update.Style &&
		stored.State == update.State
}
