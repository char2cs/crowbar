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
	locks   Locks
	holders Holders
	spaces  Spaces
	logger  Logger
}

type holding struct {
	holder      checkout.Holder
	insideSpace bool
	known       bool
}

func New(
	store Store,
	locks Locks,
	holders Holders,
	spaces Spaces,
	logger Logger,
) Rows {
	return &offeredRows{store: store, locks: locks, holders: holders, spaces: spaces, logger: logger}
}

func (r *offeredRows) Offer(facts Facts) {
	owned, found := owner.ParseKey(facts.Key)
	if !found {
		return
	}
	items, err := r.items(facts, owned)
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
	held := r.held(facts, owned.Root)
	provisioned := isProvisioned(facts, held)
	items = []State{}
	if !locked {
		items = append(items, offered(discard.ActionDiscard))
	}
	if provisioned {
		items = append(items, offered(toggleOf(locked)))
	}
	return append(items, repairItems(facts, held, provisioned)...), nil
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
) holding {
	failed := facts.Phase == record.PhaseFailed
	unplacedReady := facts.Path == "" && facts.Phase == record.PhaseReady
	if !failed && !unplacedReady {
		return holding{}
	}
	holder, err := r.holders.ResolveHolder(repo, facts.Branch)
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
	return holding{holder: holder, insideSpace: owner.Inside(root, holder.Path), known: true}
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
	provisioned bool,
) []State {
	switch {
	case facts.Phase == record.PhaseFailed && provisioned:
		return []State{offered(plan.RetryAction)}
	case !held.known:
		return nil
	case facts.Phase == record.PhaseReady:
		return readyItems(facts, held)
	}
	switch held.holder.Repair(held.insideSpace) {
	case checkout.RepairRetry:
		return []State{offered(plan.RetryAction)}
	case checkout.RepairDetach:
		return []State{detach(facts.Branch, held.holder.Path)}
	case checkout.RepairNone:
	}
	return nil
}

func readyItems(
	facts Facts,
	held holding,
) []State {
	if held.holder.Kind != checkout.Free && !held.insideSpace {
		return nil
	}
	return []State{detach(facts.Branch, held.holder.Path)}
}

func toggleOf(locked bool) string {
	if locked {
		return keeper.ActionUnlock
	}
	return keeper.ActionLock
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
