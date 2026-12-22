package lock_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/lockstore"

	surface "github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
	kv "github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
	keeper "github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	site "github.com/char2cs/crowbar/extensions/git/internal/lock/site"

	"go.bytecodealliance.org/cm"

	witconstraints "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/constraints"
	witdecorations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/decorations"
	witstorage "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakestorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/host/constraint"
	decorationlock "github.com/char2cs/crowbar/extensions/git/internal/host/decoration/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/lock"
)

type (
	decorated    = cm.Result[witdecorations.Error, struct{}, witdecorations.Error]
	constrained  = cm.Result[witconstraints.Error, struct{}, witconstraints.Error]
	getResult    = cm.Result[witstorage.OptionEntryShape, cm.Option[witstorage.Entry], witstorage.Error]
	setResult    = cm.Result[witstorage.ErrorShape, uint64, witstorage.Error]
	deleteResult = cm.Result[witstorage.Error, struct{}, witstorage.Error]
	listResult   = cm.Result[witstorage.ErrorShape, cm.List[string], witstorage.Error]
)

type host struct {
	store       *fakestorage.Storage
	decorations map[string][]witdecorations.Decoration
	rules       map[string][]string
	refuseDeny  bool
}

func newHost() *host {
	return &host{
		store:       fakestorage.NewStorage(fault.NewFaults()),
		decorations: map[string][]witdecorations.Decoration{},
		rules:       map[string][]string{},
	}
}

func (h *host) decorationImports() surface.Imports {
	return surface.Imports{
		Get: func(
			target witdecorations.Target,
			surfaceName string,
		) cm.List[witdecorations.Decoration] {
			return cm.ToList(h.decorations[*target.Folder()+" "+surfaceName])
		},
		Set: func(
			target witdecorations.Target,
			surfaceName string,
			items cm.List[witdecorations.Decoration],
		) decorated {
			h.decorations[*target.Folder()+" "+surfaceName] = items.Slice()
			return cm.OK[decorated](struct{}{})
		},
		Clear: func(
			target witdecorations.Target,
			surfaceName string,
		) decorated {
			delete(h.decorations, *target.Folder()+" "+surfaceName)
			return cm.OK[decorated](struct{}{})
		},
	}
}

func (h *host) constraintImports() constraint.Imports {
	return constraint.Imports{
		Set: func(
			target witconstraints.Target,
			rules cm.List[witconstraints.Constraint],
		) constrained {
			names := make([]string, 0, rules.Len())
			for _, rule := range rules.Slice() {
				names = append(names, rule.On.String()+" "+rule.Effect.String())
			}
			if h.refuseDeny && len(names) == 2 {
				return cm.Err[constrained](types.ErrorDenied(types.DenialRefused("no fs grant")))
			}
			h.rules[*target.Folder()] = names
			return cm.OK[constrained](struct{}{})
		},
		Clear: func(target witconstraints.Target) constrained {
			delete(h.rules, *target.Folder())
			return cm.OK[constrained](struct{}{})
		},
	}
}

func (h *host) storeImports() kv.Imports {
	return kv.Imports{
		Get: func(key string) getResult {
			entry, found, _ := h.store.Get(key)
			if !found {
				return cm.OK[getResult](cm.None[witstorage.Entry]())
			}
			return cm.OK[getResult](cm.Some(witstorage.Entry{Value: cm.ToList(entry.Value), Revision: entry.Revision}))
		},
		Set: func(
			key string,
			value cm.List[uint8],
			ifRevision cm.Option[uint64],
		) setResult {
			revision, err := h.store.Set(key, value.Slice(), ifRevision.Some())
			if err != nil {
				return cm.Err[setResult](types.ErrorConflict(revision))
			}
			return cm.OK[setResult](revision)
		},
		Delete: func(
			key string,
			ifRevision cm.Option[uint64],
		) deleteResult {
			return cm.OK[deleteResult](struct{}{})
		},
		List: func(prefix string) listResult {
			return cm.OK[listResult](cm.ToList([]string{}))
		},
	}
}

func (h *host) service() lock.Service {
	return lock.New(wire.NewDeps(wire.Ports{
		Store:       lockstore.New(h.storeImports()),
		Badges:      decorationlock.NewBadges(h.decorationImports()),
		Actions:     decorationlock.NewActions(h.decorationImports()),
		Constraints: constraint.New(h.constraintImports()),
	}))
}

func worktree() site.Folder {
	return site.Folder{ID: "f1", Owner: "repo:/r/wt:/w", Kind: scope.KindWorktree}
}

func (h *host) actionIDs() (ids []string) {
	for _, item := range h.decorations["f1 row.actions"] {
		for _, state := range item.Actions().Slice() {
			ids = append(ids, state.ID)
		}
	}
	return ids
}

func (h *host) requirePresented(
	t *testing.T,
	rules []string,
	badges int,
	action string,
) {
	t.Helper()
	sameRules := reflect.DeepEqual(h.rules["f1"], rules)
	sameActions := reflect.DeepEqual(h.actionIDs(), []string{action})
	same := sameRules && sameActions
	if !same || len(h.decorations["f1 row.badges"]) != badges {
		t.Fatalf("rules = %v badges = %d actions = %v", h.rules["f1"], len(h.decorations["f1 row.badges"]), h.actionIDs())
	}
}

func TestDepsPresentLockAndUnlockOverHostPorts(t *testing.T) {
	h := newHost()
	service := h.service()
	if err := service.Lock(worktree()); err != nil {
		t.Fatalf("lock: %v", err)
	}
	h.requirePresented(t, []string{"move run", "file-write deny"}, 1, keeper.ActionUnlock)
	if err := service.Unlock(worktree()); err != nil {
		t.Fatalf("unlock: %v", err)
	}
	h.requirePresented(t, []string{"move run"}, 0, keeper.ActionLock)
}

func TestDepsKeepTheReparentRuleWhenTheWriteDenyIsRefused(t *testing.T) {
	h := newHost()
	h.refuseDeny = true
	if err := h.service().SyncProtected(worktree()); err != nil {
		t.Fatalf("sync: %v", err)
	}
	if got := h.rules["f1"]; !reflect.DeepEqual(got, []string{"move run"}) {
		t.Fatalf("rules = %v", got)
	}
}

func TestDepsPersistTheMergeStrategyInStorage(t *testing.T) {
	h := newHost()
	service := h.service()
	if err := service.SetStrategy(worktree().Owner, scope.StrategySquash); err != nil {
		t.Fatalf("set: %v", err)
	}
	strategy, err := h.service().Strategy(worktree().Owner)
	if err != nil || strategy != scope.StrategySquash {
		t.Fatalf("strategy = %q err = %v", strategy, err)
	}
}
