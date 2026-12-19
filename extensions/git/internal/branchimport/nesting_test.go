package branchimport_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
)

type nestCase struct {
	name       string
	links      []forge.PRLink
	seeded     map[string]string
	branch     string
	wantParent map[string]string
	wantMinted []string
}

func (c nestCase) run(t *testing.T) {
	w := newWorld()
	w.links = c.links
	for branch, key := range c.seeded {
		w.place(branch, key)
	}
	if _, err := w.service().Import(call(repoKey), provision.ImportRequest{Branch: c.branch}); err != nil {
		t.Fatalf("import: %v", err)
	}
	for branch, parent := range c.wantParent {
		expect(t, "parent of "+branch, deref(w.get(worktreeKey(branch)).Spec.Parent), parent)
	}
	assertMinted(t, w, c.wantMinted)
}

func assertMinted(
	t *testing.T,
	w *world,
	wantKeys []string,
) {
	t.Helper()
	var wantThreads []string
	for _, key := range wantKeys {
		wantThreads = append(wantThreads, space+":"+key)
		minted := deref(w.get(key).Spec.ForThread)
		expect(t, "base owns a minted thread", minted != "" && minted != pending, true)
	}
	expect(t, "threads", slices.Equal(w.threads, wantThreads), true)
}

func TestImportNestsUnderTheOpenPullRequestBases(t *testing.T) {
	cases := []nestCase{
		{
			name:       "no pull request",
			branch:     "feat/b",
			wantParent: map[string]string{"feat/b": repoKey},
		},
		{
			name:       "base is the default branch",
			links:      []forge.PRLink{{Head: "feat/b", Base: main}},
			branch:     "feat/b",
			wantParent: map[string]string{"feat/b": repoKey},
		},
		{
			name:       "base is not imported yet",
			links:      []forge.PRLink{{Head: "feat/b", Base: "feat/a"}, {Head: "feat/a", Base: main}},
			branch:     "feat/b",
			wantParent: map[string]string{"feat/b": worktreeKey("feat/a"), "feat/a": repoKey},
			wantMinted: []string{worktreeKey("feat/a")},
		},
		{
			name:       "base is already imported",
			links:      []forge.PRLink{{Head: "feat/b", Base: "feat/a"}},
			seeded:     map[string]string{"feat/a": "repo:/work/app/wt:/elsewhere/a"},
			branch:     "feat/b",
			wantParent: map[string]string{"feat/b": "repo:/work/app/wt:/elsewhere/a"},
		},
		{
			name: "two bases are created root first",
			links: []forge.PRLink{
				{Head: "feat/c", Base: "feat/b"},
				{Head: "feat/b", Base: "feat/a"},
				{Head: "feat/a", Base: main},
			},
			branch: "feat/c",
			wantParent: map[string]string{
				"feat/c": worktreeKey("feat/b"),
				"feat/b": worktreeKey("feat/a"),
				"feat/a": repoKey,
			},
			wantMinted: []string{worktreeKey("feat/a"), worktreeKey("feat/b")},
		},
		{
			name:       "a cycle of bases stops at the first repeat",
			links:      []forge.PRLink{{Head: "feat/a", Base: "feat/b"}, {Head: "feat/b", Base: "feat/a"}},
			branch:     "feat/a",
			wantParent: map[string]string{"feat/a": worktreeKey("feat/b"), "feat/b": repoKey},
			wantMinted: []string{worktreeKey("feat/b")},
		},
		{
			name:       "a pull request without a base is ignored",
			links:      []forge.PRLink{{Head: "feat/b"}},
			branch:     "feat/b",
			wantParent: map[string]string{"feat/b": repoKey},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestImportKeepsGoingWhenABaseFails(t *testing.T) {
	w := newWorld()
	w.links = []forge.PRLink{{Head: "feat/b", Base: "feat/a"}}
	w.createErr["feat/a"] = errBoom
	if _, err := w.service().Import(call(repoKey), provision.ImportRequest{Branch: "feat/b"}); err != nil {
		t.Fatalf("import: %v", err)
	}
	base := w.get(worktreeKey("feat/a"))
	expect(t, "base phase", string(base.Spec.State.Phase), "failed")
	expect(t, "base owns a thread", deref(base.Spec.ForThread) != "", true)
	expectDeep(t, "base actions", w.pushed(base.Spec.Key), []string{"git.retry"})
	expect(t, "branch parent", deref(w.get(worktreeKey("feat/b")).Spec.Parent), base.Spec.Key)
}

func TestImportSkipsABaseWhoseThreadCannotBeMade(t *testing.T) {
	w := newWorld()
	w.links = []forge.PRLink{{Head: "feat/b", Base: "feat/a"}}
	w.threadErr = errBoom
	if _, err := w.service().Import(call(repoKey), provision.ImportRequest{Branch: "feat/b"}); err != nil {
		t.Fatalf("import: %v", err)
	}
	expect(t, "base thread", deref(w.get(worktreeKey("feat/a")).Spec.ForThread), "")
	expect(t, "warned", len(w.warnings) > 0, true)
}

func TestImportSkipsABaseWhosePathCannotBeAllocated(t *testing.T) {
	w := newWorld()
	w.links = []forge.PRLink{{Head: "feat/b", Base: "feat/a"}}
	w.allocateFailFor = "feat-a"
	if _, err := w.service().Import(call(repoKey), provision.ImportRequest{Branch: "feat/b"}); err != nil {
		t.Fatalf("import: %v", err)
	}
	expect(t, "base folder", w.get(worktreeKey("feat/a")).ID, "")
	expect(t, "branch parent", deref(w.get(worktreeKey("feat/b")).Spec.Parent), repoKey)
}
