package branchimport_test

import (
	"slices"
	"testing"

	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/fault"
)

type listed struct {
	Value   string  `json:"value"`
	Label   string  `json:"label"`
	Icon    *string `json:"icon"`
	Enabled bool    `json:"enabled"`
}

func choicesOf(
	t *testing.T,
	w *world,
	row string,
) (choices []listed) {
	t.Helper()
	result, err := w.service().RemoteBranches(call(row), "")
	if err != nil {
		t.Fatalf("remote branches: %v", err)
	}
	if err = codec.DecodeJSON([]byte(result.Value), &choices); err != nil {
		t.Fatalf("decode %q: %v", result.Value, err)
	}
	return choices
}

func name(value string) *string {
	return &value
}

func TestRemoteBranchesListsWhatCanBePicked(t *testing.T) {
	w := newWorld()
	w.protected = []string{"develop"}
	w.remote = []string{main, "develop", "feat/done", "feat/a", "feat/b", "feat/c", "feat/d"}
	w.place("feat/done", "repo:/work/app/wt:/elsewhere/done")
	w.links = []pull.PRLink{
		{Head: "feat/b", Base: "feat/a"},
		{Head: "feat/c", Base: "feat/b"},
		{Head: "feat/a", Base: main},
		{Head: "feat/d", Base: "feat/done"},
	}
	want := []listed{
		{Value: main, Label: main, Icon: name("lock")},
		{Value: "develop", Label: "develop", Icon: name("lock")},
		{Value: "feat/done", Label: "feat/done", Icon: name("check")},
		{Value: "feat/a", Label: "feat/a", Enabled: true},
		{Value: "feat/b", Label: "feat/b · creates 1 parent branch", Enabled: true},
		{Value: "feat/c", Label: "feat/c · creates 2 parent branches", Enabled: true},
		{Value: "feat/d", Label: "feat/d", Enabled: true},
	}
	expectDeep(t, "choices", choicesOf(t, w, repoKey), want)
}

type emptyCase struct {
	name      string
	remote    []string
	remoteErr error
	want      string
}

func (c emptyCase) run(t *testing.T) {
	w := newWorld()
	w.remote = c.remote
	w.remoteErr = c.remoteErr
	expectDeep(t, "choices", choicesOf(t, w, repoKey), []listed{{Label: c.want}})
}

func TestRemoteBranchesAnswersOneDisabledChoiceWhenThereIsNothingToPick(t *testing.T) {
	cases := []emptyCase{
		{name: "the remote cannot be reached", remoteErr: errBoom, want: "Couldn't reach the remote to list branches."},
		{name: "there is no remote", remoteErr: fault.ErrNoRemote, want: "This repository has no remote."},
		{name: "the remote has no branches", want: "No branches on the remote."},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRemoteBranchesRefusesRowsWithoutARepository(t *testing.T) {
	for _, row := range []string{"plain", heldKey} {
		_, err := newWorld().service().RemoteBranches(call(row), "")
		requireKind(t, err, problem.KindInvalid)
	}
}

func TestRemoteBranchesAnswersOnABranchRowThatGotItsOwnFolder(t *testing.T) {
	w := newWorld()
	w.place(feature, heldKey)
	stored := w.folders[heldKey]
	path := pathOf(feature)
	stored.Spec.Path = &path
	w.folders[heldKey] = stored
	if _, err := w.service().RemoteBranches(call(heldKey), ""); err != nil {
		t.Fatalf("remote branches: %v", err)
	}
}

func TestRemoteBranchesReportsAFailingFolderList(t *testing.T) {
	w := newWorld()
	w.listErr = errBoom
	if _, err := w.service().RemoteBranches(call(repoKey), ""); err == nil {
		t.Fatal("remote branches succeeded")
	}
}

func TestActionsAreRouted(t *testing.T) {
	routes := newWorld().service().Actions()
	ids := make([]string, 0, len(routes))
	for id := range routes {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	expectDeep(t, "action ids", ids, []string{"git.detach", "git.remote-branches"})
}

func TestRoutedDetachRunsTheDetach(t *testing.T) {
	w := newWorld()
	w.hold(heldKey, record.State{Phase: record.PhaseFailed, Detail: "held"})
	w.holders[feature] = checkout.Holder{Kind: checkout.HeldByExternal, Path: heldInOne}
	if _, err := w.service().Actions()["git.detach"](call(heldKey), ""); err != nil {
		t.Fatalf("detach: %v", err)
	}
	expectDeep(t, "detached", w.detached, []string{heldInOne})
}

func TestRoutedRemoteBranchesListsTheChoices(t *testing.T) {
	w := newWorld()
	result, err := w.service().Actions()["git.remote-branches"](call(repoKey), "")
	if err != nil {
		t.Fatalf("remote branches: %v", err)
	}
	expect(t, "answered", result.Value != "", true)
}
