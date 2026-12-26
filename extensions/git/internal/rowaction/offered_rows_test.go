package rowaction_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	"github.com/char2cs/crowbar/extensions/git/internal/rowaction"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

const (
	repoKey     = "repo:/work/app"
	worktreeKey = "repo:/work/app/wt:/work/wt"
	branchKey   = "repo:/work/app/branch:feat"
	spaceRoot   = "/work"
)

var errFault = errors.New("fault")

type world struct {
	locked  bool
	lockErr error
	holder  checkout.Holder
	holdErr error
	rootErr error
	setErr  error
	sets    [][]rowaction.State
	asked   []string
	warned  []string
	listed  [][]checkout.Entry
}

func (w *world) HolderIn(
	repo string,
	entries []checkout.Entry,
	branch string,
) (
	checkout.Holder,
	error,
) {
	w.listed = append(w.listed, entries)
	return w.holder, w.holdErr
}

func (w *world) Set(
	_ string,
	items []rowaction.State,
) error {
	w.sets = append(w.sets, items)
	return w.setErr
}

func (w *world) Check(
	string,
	scope.Operation,
) error {
	if w.locked {
		return veto.RefusedError{Operation: scope.Remove, Reason: "locked"}
	}
	return w.lockErr
}

func (w *world) ResolveHolder(
	repo string,
	branch string,
) (
	checkout.Holder,
	error,
) {
	w.asked = append(w.asked, repo+"@"+branch)
	return w.holder, w.holdErr
}

func (w *world) Root(string) (
	string,
	error,
) {
	return spaceRoot, w.rootErr
}

func (w *world) Warn(message string) {
	w.warned = append(w.warned, message)
}

func (w *world) rows() rowaction.Rows {
	return rowaction.New(w, w, w, w, w)
}

func ids(names ...string) (items []rowaction.State) {
	items = []rowaction.State{}
	for _, name := range names {
		items = append(items, rowaction.State{ID: name, Enabled: true})
	}
	return items
}

func detaching(
	path string,
	before ...string,
) []rowaction.State {
	params := map[string]string{"branch": "feat", "checkout": path}
	return append(ids(before...), rowaction.State{ID: "git.detach", Enabled: true, Params: params})
}

type offerCase struct {
	name   string
	key    string
	path   string
	phase  record.Phase
	detail string
	world  world
	want   []rowaction.State
}

func (tc offerCase) run(t *testing.T) {
	w := tc.world
	facts := rowaction.Facts{ID: "f1", Key: tc.key, Space: "s1", Branch: "feat", Path: tc.path, Phase: tc.phase, Detail: tc.detail}
	w.rows().Offer(facts)
	w.rows().Offer(facts)
	twice := [][]rowaction.State{tc.want, tc.want}
	if !reflect.DeepEqual(w.sets, twice) {
		t.Fatalf("sets = %+v, want twice %+v", w.sets, tc.want)
	}
}

func TestOfferSetsTheRowActions(t *testing.T) {
	inside := checkout.Holder{Kind: checkout.HeldByExternal, Path: "/work/app"}
	outside := checkout.Holder{Kind: checkout.HeldByExternal, Path: "/elsewhere"}
	managed := checkout.Holder{Kind: checkout.HeldByManaged, Path: "/crowbar/wt"}
	ready, busy, failed := record.PhaseReady, record.PhaseBusy, record.PhaseFailed
	cases := []offerCase{
		{name: "repo", key: repoKey, path: spaceRoot, phase: ready, want: ids("git.import", "git.import-branches", "git.remove")},
		{name: "failed repo", key: repoKey, path: spaceRoot, phase: failed, detail: "boom", want: ids("git.import", "git.import-branches", "git.remove")},
		{name: "not a repository", key: repoKey, path: spaceRoot, phase: failed, detail: "not a git repository", want: ids("git.remove")},
		{name: "provisioned", key: worktreeKey, path: "/work/wt", phase: ready, want: ids("git.discard", "git.lock")},
		{name: "locked", key: worktreeKey, path: "/work/wt", phase: ready, world: world{locked: true}, want: ids("git.unlock")},
		{name: "busy unplaced", key: worktreeKey, phase: busy, want: ids("git.discard")},
		{name: "busy placed", key: worktreeKey, path: "/work/wt", phase: busy, want: ids("git.discard", "git.lock")},
		{name: "ready unplaced held inside", key: branchKey, phase: ready, world: world{holder: inside}, want: detaching("/work/app", "git.discard")},
		{name: "ready unplaced held outside", key: branchKey, phase: ready, world: world{holder: outside}, want: ids("git.discard")},
		{name: "ready unplaced free", key: branchKey, phase: ready, want: detaching("", "git.discard")},
		{name: "failed provisioned", key: worktreeKey, path: "/work/wt", phase: failed, world: world{holder: checkout.Holder{Kind: checkout.HeldByExternal, Path: "/work/wt"}}, want: ids("git.discard", "git.lock", "git.retry")},
		{name: "failed free", key: worktreeKey, path: "/work/wt", phase: failed, want: ids("git.discard", "git.retry")},
		{name: "failed managed", key: branchKey, phase: failed, world: world{holder: managed}, want: ids("git.discard", "git.retry")},
		{name: "failed held inside", key: branchKey, phase: failed, world: world{holder: inside}, want: detaching("/work/app", "git.discard")},
		{name: "failed held by home inside", key: branchKey, phase: failed, world: world{holder: checkout.Holder{Kind: checkout.HeldByHome, Path: "/work/app"}}, want: detaching("/work/app", "git.discard")},
		{name: "failed held outside", key: branchKey, phase: failed, world: world{holder: outside}, want: ids("git.discard")},
		{name: "holder fault", key: branchKey, phase: failed, world: world{holdErr: errFault}, want: ids("git.discard")},
		{name: "root fault", key: branchKey, phase: failed, world: world{holder: inside, rootErr: errFault}, want: ids("git.discard")},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type faultCase struct {
	name  string
	key   string
	world world
	sets  int
	warns int
}

func (tc faultCase) run(t *testing.T) {
	w := tc.world
	w.rows().Offer(rowaction.Facts{ID: "f1", Key: tc.key, Branch: "feat", Phase: record.PhaseFailed})
	if len(w.sets) != tc.sets || len(w.warned) != tc.warns {
		t.Fatalf("sets = %d warned = %v", len(w.sets), w.warned)
	}
}

func TestOfferLogsFaults(t *testing.T) {
	cases := []faultCase{
		{name: "not a git row", key: "user:1"},
		{name: "lock fault sets nothing", key: branchKey, world: world{lockErr: errFault}, warns: 1},
		{name: "holder fault logs", key: branchKey, world: world{holdErr: errFault}, sets: 1, warns: 1},
		{name: "set fault logs", key: repoKey, world: world{setErr: errFault}, sets: 1, warns: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestOfferAsksTheHolderOfTheBranchInTheRepo(t *testing.T) {
	w := &world{}
	w.rows().Offer(rowaction.Facts{ID: "f1", Key: branchKey, Branch: "feat", Phase: record.PhaseFailed})
	if !reflect.DeepEqual(w.asked, []string{"/work/app@feat"}) {
		t.Fatalf("asked = %v", w.asked)
	}
}

func TestOfferListedReadsTheHolderFromTheGivenListing(t *testing.T) {
	entries := []checkout.Entry{{Path: "/work/app", Branch: "feat"}}
	w := &world{holder: checkout.Holder{Kind: checkout.HeldByExternal, Path: "/work/app"}}
	w.rows().OfferListed(rowaction.Facts{ID: "f1", Key: branchKey, Branch: "feat", Phase: record.PhaseFailed}, entries)
	sameListing := reflect.DeepEqual(w.listed, [][]checkout.Entry{entries})
	want := [][]rowaction.State{detaching("/work/app", "git.discard")}
	fromListing := sameListing && len(w.asked) == 0
	if !fromListing || !reflect.DeepEqual(w.sets, want) {
		t.Fatalf("listed = %v asked = %v sets = %+v", w.listed, w.asked, w.sets)
	}
}
