package rowaction

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/plan"
	"github.com/char2cs/crowbar/extensions/git/internal/discard"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/failure"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	"github.com/char2cs/crowbar/extensions/git/internal/rowaction/port"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

const (
	actionImport         = "git.import"
	actionImportBranches = "git.import-branches"
	paramBranch          = "branch"
	paramCheckout        = "checkout"
)

type offeredRows struct {
	store   Store
	locks   port.Locks
	holders port.Holders
	spaces  port.Spaces
	logger  port.Logger
}

func New(
	store Store,
	locks port.Locks,
	holders port.Holders,
	spaces port.Spaces,
	logger port.Logger,
) Rows {
	return &offeredRows{store: store, locks: locks, holders: holders, spaces: spaces, logger: logger}
}

type resolve func(
	repo string,
	branch string,
) (
	holder checkout.Holder,
	err error,
)

func (r *offeredRows) Offer(facts Facts) {
	r.offer(facts, r.holders.ResolveHolder)
}

func (r *offeredRows) OfferListed(
	facts Facts,
	listed []checkout.Entry,
) {
	r.offer(facts, func(
		repo string,
		branch string,
	) (
		holder checkout.Holder,
		err error,
	) {
		return r.holders.HolderIn(repo, listed, branch)
	})
}

func (r *offeredRows) offer(
	facts Facts,
	holderOf resolve,
) {
	owned, found := owner.ParseKey(facts.Key)
	if !found {
		return
	}
	items, err := r.items(facts, owned, holderOf)
	if err == nil {
		err = r.store.Set(facts.ID, items)
	}
	if err != nil {
		r.warn(facts, err)
	}
}

func (r *offeredRows) items(
	facts Facts,
	owned owner.Owner,
	holderOf resolve,
) (
	items []State,
	err error,
) {
	if owned.Kind == owner.KindRepo {
		return repoItems(facts), nil
	}
	locked, err := r.locked(facts.Key)
	if err != nil {
		return nil, err
	}
	held := r.held(facts, owned.Root, holderOf)
	provisioned := isProvisioned(facts, held)
	items = []State{}
	if !locked {
		items = append(items, offered(discard.ActionDiscard))
	}
	switch {
	case provisioned && locked:
		items = append(items, offered(keeper.ActionUnlock))
	case provisioned:
		items = append(items, offered(keeper.ActionLock))
	}
	if provisioned && facts.Phase == record.PhaseFailed {
		return append(items, offered(plan.RetryAction)), nil
	}
	return append(items, repairItems(facts, held)...), nil
}

func repoItems(facts Facts) []State {
	if facts.Detail == failure.NotRepositoryReason {
		return []State{offered(discard.ActionRemove)}
	}
	return []State{offered(actionImport), offered(actionImportBranches), offered(discard.ActionRemove)}
}

func (r *offeredRows) locked(key string) (
	locked bool,
	err error,
) {
	err = r.locks.Check(key, scope.Remove)
	var refused veto.RefusedError
	if errors.As(err, &refused) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("check lock of %s: %w", key, err)
	}
	return false, nil
}

func (r *offeredRows) held(
	facts Facts,
	repo string,
	holderOf resolve,
) holding {
	failed := facts.Phase == record.PhaseFailed
	unplacedReady := facts.Path == "" && facts.Phase == record.PhaseReady
	if !failed && !unplacedReady {
		return holding{}
	}
	holder, err := holderOf(repo, facts.Branch)
	if err != nil {
		r.warn(facts, fmt.Errorf("resolve holder of %s: %w", facts.Branch, err))
		return holding{}
	}
	if holder.Kind == checkout.Free {
		return holding{holder: holder, known: true}
	}
	root, err := r.spaces.Root(facts.Space)
	if err != nil {
		r.warn(facts, fmt.Errorf("root of space %s: %w", facts.Space, err))
		return holding{}
	}
	return holding{holder: holder, root: root, known: true}
}

func isProvisioned(
	facts Facts,
	held holding,
) bool {
	if facts.Path == "" {
		return false
	}
	return facts.Phase != record.PhaseFailed || held.holder.Path == facts.Path
}

func repairItems(
	facts Facts,
	held holding,
) []State {
	switch {
	case !held.known:
		return nil
	case facts.Phase == record.PhaseReady:
		return readyItems(facts, held)
	}
	switch {
	case held.holder.Retryable():
		return []State{offered(plan.RetryAction)}
	case held.holder.Detachable(held.root):
		return []State{detach(facts.Branch, held.holder.Path)}
	}
	return nil
}

func readyItems(
	facts Facts,
	held holding,
) []State {
	if held.holder.Kind != checkout.Free && !owner.Inside(held.root, held.holder.Path) {
		return nil
	}
	return []State{detach(facts.Branch, held.holder.Path)}
}

func offered(id string) State {
	return State{ID: id, Enabled: true}
}

func detach(
	branch string,
	path string,
) State {
	item := offered(plan.DetachAction)
	item.Params = map[string]string{paramBranch: branch, paramCheckout: path}
	return item
}

func (r *offeredRows) warn(
	facts Facts,
	err error,
) {
	r.logger.Warn("rowaction: " + facts.Key + ": " + err.Error())
}
