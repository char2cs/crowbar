package owner

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owned"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type OwnerUpsert struct {
	Space       string
	Owner       folder.Owner
	Key         string
	ID          string
	Spec        OwnerSpec
	ExpectedRev uint64
	Paths       owned.OwnerAllowed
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
		return owned.Unchanged(current, c.Space)
	}
	return next
}

func (c OwnerUpsert) next(
	current *ledger.Aggregate,
) (
	next ledger.Aggregate,
	err error,
) {
	aggregate, tree, err := owned.Load(current, c.Space)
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
	tree domaintree.Tree,
	spec OwnerSpec,
) (
	written domaintree.Tree,
	err error,
) {
	stored, found := owned.FindOwned(tree, c.Owner, c.Key)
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
		return OwnerSpec{}, owned.ErrUserOwner
	}
	spec = c.Spec
	if spec.State, err = owned.Normalized(spec.State); err != nil {
		return OwnerSpec{}, err
	}
	return spec, nil
}

func (c OwnerUpsert) create(
	tree domaintree.Tree,
	spec OwnerSpec,
) (
	created domaintree.Tree,
	err error,
) {
	if c.ExpectedRev != 0 {
		return domaintree.Tree{}, owned.ErrStale
	}
	if err = c.checkPath(spec.Path, ""); err != nil {
		return domaintree.Tree{}, err
	}
	made, err := folder.New(c.ID, c.Space, c.Owner, c.Key)
	if err != nil {
		return domaintree.Tree{}, err
	}
	made.Parent = spec.Parent
	made.Path = spec.Path
	made.Style = spec.Style
	made.State = spec.State
	made = folder.Restore(made, c.Owner, spec.ForThread)
	return tree.InsertFolder(made, len(tree.Children(spec.Parent)))
}

func (c OwnerUpsert) update(
	tree domaintree.Tree,
	stored folder.Folder,
	spec OwnerSpec,
) (
	updated domaintree.Tree,
	err error,
) {
	if c.ExpectedRev != 0 && c.ExpectedRev != stored.Rev {
		return domaintree.Tree{}, owned.ErrStale
	}
	if err = c.checkPath(spec.Path, stored.Path); err != nil {
		return domaintree.Tree{}, err
	}
	update := domaintree.Update{
		Rev:       stored.Rev,
		Parent:    owned.KeptPlacement(tree, stored, spec.Parent),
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
		return owned.ErrPathOutside
	}
	return nil
}

func sameAs(
	stored folder.Folder,
	update domaintree.Update,
) bool {
	keepsForThread := update.ForThread == "" || update.ForThread == stored.ForThread()
	return !stored.Detached &&
		keepsForThread &&
		stored.Parent == update.Parent &&
		stored.Path == update.Path &&
		stored.Style == update.Style &&
		stored.State == update.State
}
