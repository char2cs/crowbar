package discard_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/fault"
	discardrequest "github.com/char2cs/crowbar/extensions/git/internal/discard/request"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/risk"
	discardtree "github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

type countCase struct {
	name      string
	setup     func(*world)
	request   discardrequest.CountRequest
	want      risk.Risk
	wantErr   func(*testing.T, error)
	wantRisks []risk.Query
}

func seedCounts(w *world) {
	w.risks[riskKey("/crowbar/b", "")] = risk.Risk{UncommittedFiles: 2}
	w.risks[riskKey("/crowbar/c", "")] = risk.Risk{UncommittedFiles: 1}
	w.risks[riskKey("/crowbar/a", "")] = risk.Risk{UnmergedCommits: 1}
	w.risks[riskKey("/crowbar/a", "feat/a")] = risk.Risk{UnmergedCommits: 4}
	w.risks[riskKey("/crowbar/l", "")] = risk.Risk{UncommittedFiles: 7}
	w.risks[riskKey("/crowbar/d", "")] = risk.Risk{UnmergedCommits: 5}
}

func TestWorkAtRiskCountsEachVariant(t *testing.T) {
	cases := []countCase{
		{
			name:    "box unticked keeps the branch",
			setup:   seedCounts,
			request: discardrequest.CountRequest{Space: space, Key: aKey},
			want:    risk.Risk{UncommittedFiles: 3, UnmergedCommits: 1},
			wantRisks: []risk.Query{
				{Repo: "/r", Worktree: "/crowbar/b"},
				{Repo: "/r", Worktree: "/crowbar/c"},
				{Repo: "/r", Worktree: "/crowbar/a"},
			},
		},
		{
			name:    "box ticked adds the branch tip of the discarded row only",
			setup:   seedCounts,
			request: discardrequest.CountRequest{Space: space, Key: aKey, DropBranch: true},
			want:    risk.Risk{UncommittedFiles: 3, UnmergedCommits: 4},
			wantRisks: []risk.Query{
				{Repo: "/r", Worktree: "/crowbar/b"},
				{Repo: "/r", Worktree: "/crowbar/c"},
				{Repo: "/r", Worktree: "/crowbar/a", DropBranch: "feat/a"},
			},
		},
		{
			name:    "a repo sums its keep-branch count over every worktree, locked ones included",
			setup:   seedCounts,
			request: discardrequest.CountRequest{Space: space, Key: repoKey, DropBranch: true},
			want:    risk.Risk{UncommittedFiles: 10, UnmergedCommits: 6},
			wantRisks: []risk.Query{
				{Repo: "/r", Worktree: "/crowbar/b"},
				{Repo: "/r", Worktree: "/crowbar/c"},
				{Repo: "/r", Worktree: "/crowbar/l"},
				{Repo: "/r", Worktree: "/crowbar/a"},
				{Repo: "/r", Worktree: "/crowbar/d"},
			},
		},
		{
			name:    "a placeholder has nothing at risk",
			setup:   seedCounts,
			request: discardrequest.CountRequest{Space: space, Key: holderKey},
		},
		{
			name:    "an unknown row",
			setup:   nothing,
			request: discardrequest.CountRequest{Space: space, Key: "wt:none"},
			wantErr: requireType[fault.NotFoundError],
		},
		{
			name:    "a locked row",
			setup:   nothing,
			request: discardrequest.CountRequest{Space: space, Key: lockedKey},
			wantErr: requireType[fault.RefusedError],
		},
		{
			name:      "a failing assessment",
			setup:     failing("risks"),
			request:   discardrequest.CountRequest{Space: space, Key: bKey},
			wantErr:   requireIs(errBoom),
			wantRisks: []risk.Query{{Repo: "/r", Worktree: "/crowbar/b"}},
		},
		{
			name:    "a failing listing",
			setup:   failing("folders.list"),
			request: discardrequest.CountRequest{Space: space, Key: bKey},
			wantErr: requireIs(errBoom),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (tc countCase) run(t *testing.T) {
	w := newWorld()
	tc.setup(w)
	got, err := w.service().WorkAtRisk(tc.request)
	requireOutcome(t, err, tc.wantErr)
	if got != tc.want {
		t.Fatalf("risk = %+v, want %+v", got, tc.want)
	}
	requireQueries(t, w.queries, tc.wantRisks)
	requireCalls(t, w.calls, nil)
}

func TestDiscardRefusesWithTheSummedWorkAtRisk(t *testing.T) {
	cases := []discardCase{
		{
			name:      "summed over the row and its unlocked descendants",
			setup:     atRisk,
			request:   request(aKey),
			wantErr:   requireWorkAtRisk("2 uncommitted files · 1 unmerged commit"),
			wantRisks: subtreeQueries(),
		},
		{
			name:      "a failing assessment",
			setup:     failing("risks"),
			request:   request(aKey),
			wantErr:   requireIs(errBoom),
			wantRisks: []risk.Query{bQuery()},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestWorkAtRiskAnswersWithTheShapeThePageReads(t *testing.T) {
	w := newWorld()
	atRisk(w)
	got, err := invoke(t, w, discard.ActionWorkAtRisk, invocation.Call{FolderKey: "wt:a"}, `{"dropBranch":false}`)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"label":"","branch":"feat/a","defaultBranch":false,"uncommittedFiles":2,"unmergedCommits":1,"branches":[` +
		`{"branch":"feat/b","risk":{"uncommittedFiles":2,"unmergedCommits":0}},` +
		`{"branch":"feat/a","risk":{"uncommittedFiles":0,"unmergedCommits":1}}],"threads":0}`
	if got.Value != want {
		t.Fatalf("value = %s, want %s", got.Value, want)
	}
}

func TestFolderLabelAnswersAJSONString(t *testing.T) {
	w := newWorld()
	w.edit(aKey, func(folder *discardtree.Folder) { folder.Label = "Fix" })
	got, err := invoke(t, w, discard.ActionFolderLabel, invocation.Call{FolderKey: "wt:a"}, ``)
	if err != nil {
		t.Fatal(err)
	}
	if got.Value != `"Fix"` {
		t.Fatalf("value = %s", got.Value)
	}
}

type labelCase struct {
	name    string
	setup   func(*world)
	key     string
	want    string
	wantErr func(*testing.T, error)
}

func TestLabelReadsTheStoredRecordOnly(t *testing.T) {
	cases := []labelCase{
		{
			name:  "a repo",
			setup: func(w *world) { w.edit(repoKey, func(f *discardtree.Folder) { f.Label = "crowbar" }) },
			key:   repoKey,
			want:  "crowbar",
		},
		{
			name:  "a worktree",
			setup: func(w *world) { w.edit(aKey, func(f *discardtree.Folder) { f.Label = "feat/a" }) },
			key:   aKey,
			want:  "feat/a",
		},
		{name: "an unknown row", setup: nothing, key: "wt:none", wantErr: requireType[fault.NotFoundError]},
		{name: "a failing listing", setup: failing("folders.list"), key: aKey, wantErr: requireIs(errBoom)},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (tc labelCase) run(t *testing.T) {
	w := newWorld()
	tc.setup(w)
	got, err := w.service().Label(space, tc.key)
	requireOutcome(t, err, tc.wantErr)
	if got != tc.want {
		t.Fatalf("label = %q, want %q", got, tc.want)
	}
	requireQueries(t, w.queries, nil)
	requireCalls(t, w.calls, nil)
}

type answerCase struct {
	name    string
	setup   func(*world)
	request discardrequest.CountRequest
	want    risk.Answer
	wantErr func(*testing.T, error)
}

func TestAnswerCarriesTheFolderAndItsCounts(t *testing.T) {
	cases := []answerCase{
		{
			name:    "a non-default branch with its tip counted when the box is ticked",
			setup:   labelled(aKey, "feat/a"),
			request: discardrequest.CountRequest{Space: space, Key: aKey, DropBranch: true},
			want: risk.Answer{
				Label: "feat/a", Branch: "feat/a", UncommittedFiles: 3, UnmergedCommits: 4,
				Branches: []risk.BranchRisk{
					{Branch: "feat/b", Risk: risk.Risk{UncommittedFiles: 2}},
					{Branch: "feat/c", Risk: risk.Risk{UncommittedFiles: 1}},
					{Branch: "feat/a", Risk: risk.Risk{UnmergedCommits: 4}},
				},
			},
		},
		{
			name:    "the default branch",
			setup:   labelled(defaultKey, "main"),
			request: discardrequest.CountRequest{Space: space, Key: defaultKey},
			want: risk.Answer{
				Label: "main", Branch: "main", DefaultBranch: true, UnmergedCommits: 5,
				Branches: []risk.BranchRisk{
					{Branch: "main", Risk: risk.Risk{UnmergedCommits: 5}},
				},
			},
		},
		{
			name:    "a repo with several worktrees sums its keep-branch count",
			setup:   labelled(repoKey, "crowbar"),
			request: discardrequest.CountRequest{Space: space, Key: repoKey},
			want: risk.Answer{
				Label: "crowbar", Branch: "main", DefaultBranch: true, UncommittedFiles: 10, UnmergedCommits: 6,
				Branches: []risk.BranchRisk{
					{Branch: "feat/b", Risk: risk.Risk{UncommittedFiles: 2}},
					{Branch: "feat/c", Risk: risk.Risk{UncommittedFiles: 1}},
					{Branch: "protected", Risk: risk.Risk{UncommittedFiles: 7}},
					{Branch: "feat/a", Risk: risk.Risk{UnmergedCommits: 1}},
					{Branch: "main", Risk: risk.Risk{UnmergedCommits: 5}},
				},
			},
		},
		{
			name:    "a repo counts the threads that go with its rows",
			setup:   func(w *world) { labelled(repoKey, "crowbar")(w); seedRepo(w) },
			request: discardrequest.CountRequest{Space: space, Key: repoKey},
			want: risk.Answer{
				Label: "crowbar", Branch: "main", DefaultBranch: true, UncommittedFiles: 10, UnmergedCommits: 6, Threads: 5,
				Branches: []risk.BranchRisk{
					{Branch: "feat/b", Risk: risk.Risk{UncommittedFiles: 2}},
					{Branch: "feat/c", Risk: risk.Risk{UncommittedFiles: 1}},
					{Branch: "protected", Risk: risk.Risk{UncommittedFiles: 7}},
					{Branch: "feat/a", Risk: risk.Risk{UnmergedCommits: 1}},
					{Branch: "main", Risk: risk.Risk{UnmergedCommits: 5}},
				},
			},
		},
		{
			name:    "a placeholder has nothing at risk",
			setup:   seedCounts,
			request: discardrequest.CountRequest{Space: space, Key: holderKey},
			want: risk.Answer{
				Branch:   "feat/p",
				Branches: []risk.BranchRisk{},
			},
		},
		{
			name:    "an unknown row",
			setup:   nothing,
			request: discardrequest.CountRequest{Space: space, Key: "wt:none"},
			wantErr: requireType[fault.NotFoundError],
		},
		{
			name:    "a failing default branch read",
			setup:   failing("default-branch"),
			request: discardrequest.CountRequest{Space: space, Key: bKey},
			wantErr: requireIs(errBoom),
		},
		{
			name:    "a failing assessment",
			setup:   failing("risks"),
			request: discardrequest.CountRequest{Space: space, Key: bKey},
			wantErr: requireIs(errBoom),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (tc answerCase) run(t *testing.T) {
	w := newWorld()
	tc.setup(w)
	got, err := w.service().Answer(tc.request)
	requireOutcome(t, err, tc.wantErr)
	if !reflect.DeepEqual(got, tc.want) {
		t.Fatalf("answer = %+v, want %+v", got, tc.want)
	}
}
