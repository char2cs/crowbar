package owner

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owned"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/storage"
)

type Upsert struct {
	Space       string
	Owner       folder.Owner
	Key         string
	ID          string
	Spec        Spec
	ExpectedRev uint64
	Paths       owned.Allowed
}

func (c Upsert) AggregateID() string {
	return c.Space
}

func (c Upsert) EventName() string {
	return "folder.owner-upserted." + c.Space
}

func (c Upsert) ShouldSnapshot() bool {
	return true
}

func (c Upsert) Validate(
	current *ledger.Aggregate,
) error {
	_, err := c.next(current)
	return err
}

func (c Upsert) EmitEvent(
	current *ledger.Aggregate,
) ledger.Aggregate {
	next, err := c.next(current)
	if err != nil {
		return owned.Unchanged(current, c.Space)
	}
	return next
}

func (c Upsert) next(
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

func (c Upsert) write(
	tree domaintree.Tree,
	spec Spec,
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

func (c Upsert) wrap(
	err error,
) error {
	return fmt.Errorf("folder: upsert %s: %w", c.Key, err)
}

func (c Upsert) checked() (
	spec Spec,
	err error,
) {
	if c.Owner.IsUser() {
		return Spec{}, owned.ErrUserOwner
	}
	spec = c.Spec
	if spec.State, err = owned.Normalized(spec.State); err != nil {
		return Spec{}, err
	}
	return spec, nil
}

func (c Upsert) create(
	tree domaintree.Tree,
	spec Spec,
) (
	created domaintree.Tree,
	err error,
) {
	if c.ExpectedRev != 0 {
		return domaintree.Tree{}, storage.Conflict{}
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

func (c Upsert) update(
	tree domaintree.Tree,
	stored folder.Folder,
	spec Spec,
) (
	updated domaintree.Tree,
	err error,
) {
	if c.ExpectedRev != 0 && c.ExpectedRev != stored.Rev {
		return domaintree.Tree{}, storage.Conflict{Revision: stored.Rev}
	}
	if err = c.checkPath(spec.Path, stored.Path); err != nil {
		return domaintree.Tree{}, err
	}
	update := domaintree.Update{
		Rev:       stored.Rev,
		Parent:    owned.KeptPlacement(tree, stored, spec.Parent),
		Path:      keptPath(tree, stored, spec.Path),
		Style:     spec.Style,
		State:     spec.State,
		ForThread: spec.ForThread,
	}
	if sameAs(stored, update) {
		return tree, nil
	}
	return tree.Update(stored.ID, update)
}

func keptPath(
	tree domaintree.Tree,
	stored folder.Folder,
	path string,
) string {
	if path == "" && tree.HoldsThreads(stored.ID) {
		return stored.Path
	}
	return path
}

func (c Upsert) checkPath(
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
