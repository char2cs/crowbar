package collect_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/collect"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/ignorefile"
)

func TestCollectReadsGitignoreAndExclude(t *testing.T) {
	tests := []ignorefile.PatternCase{
		{
			Name:     "root gitignore and exclude",
			Checkout: ignorefile.Repo(),
			Files:    map[string]string{ignorefile.RepoRoot + "/.gitignore": "# c\n\nnode_modules/\n*.log\r\n", ignorefile.RepoRoot + "/.git/info/exclude": "secret\n"},
			Want:     []string{"secret", "node_modules/", "*.log", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "linked worktree has no exclude and its git file is not read",
			Checkout: ignorefile.Tree(),
			Files:    map[string]string{ignorefile.TreeRoot + "/.gitignore": "a\n", ignorefile.TreeRoot + "/.git": "gitdir: /x", ignorefile.TreeRoot + "/.git/info/exclude": "secret\n"},
			Want:     []string{"a", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "a repo whose git directory is elsewhere reads the exclude there",
			Checkout: ignorefile.Repo(),
			Files:    map[string]string{ignorefile.RepoRoot + "/.git": "gitdir: /x", "/main/.git/info/exclude": "secret\n"},
			GitPath:  "/main/.git/info/exclude",
			Want:     []string{"secret", "!/.git/", "!/.git/**"},
		},
	}
	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) { test.Run(t) })
	}
}

func rooted(files map[string]string) (
	found map[string]string,
) {
	found = map[string]string{}
	for name, content := range files {
		found[ignorefile.RepoRoot+"/"+name] = content
	}
	return found
}

func TestIgnorePatternsFollowDevelopSources(t *testing.T) {
	tests := []ignorefile.PatternCase{
		{
			Name:     "root gitignore and exclude",
			Checkout: ignorefile.Repo(),
			Files:    rooted(map[string]string{".gitignore": "# c\n\nnode_modules/\n*.log\r\n", ".git/info/exclude": "secret\n"}),
			Want:     []string{"secret", "node_modules/", "*.log", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "nested gitignore is rewritten",
			Checkout: ignorefile.Repo(),
			Files:    rooted(map[string]string{"web/.gitignore": "dist\n/out\nsrc/gen\n!keep\n", "a.txt": ""}),
			Want:     []string{"/web/**/dist", "/web/out", "/web/src/gen", "!/web/**/keep", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "ignored directories are not entered",
			Checkout: ignorefile.Repo(),
			Files:    rooted(map[string]string{".gitignore": "build/\n", "build/.gitignore": "x\n"}),
			Want:     []string{"build/", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "nested ignore patterns skip nested directories",
			Checkout: ignorefile.Repo(),
			Files:    rooted(map[string]string{"sub/.gitignore": "build/\n", "sub/build/.gitignore": "x\n", "sub/deep/build/.gitignore": "y\n"}),
			Want:     []string{"/sub/**/build/", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "double star patterns skip directories at any depth",
			Checkout: ignorefile.Repo(),
			Files:    rooted(map[string]string{".gitignore": "**/target/\n", "a/b/target/.gitignore": "x\n"}),
			Want:     []string{"**/target/", "!/.git/", "!/.git/**"},
		},
		{
			Name:     "git directory is not entered",
			Checkout: ignorefile.Repo(),
			Files:    rooted(map[string]string{".git/.gitignore": "x\n"}),
			Want:     []string{"!/.git/", "!/.git/**"},
		},
	}
	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) { test.Run(t) })
	}
}

type orderCase struct {
	name    string
	ignored []string
	files   map[string]string
	want    []string
}

func (tc orderCase) run(t *testing.T) {
	w := ignorefile.New()
	w.Files = rooted(tc.files)
	checkout := ignorefile.Repo()
	checkout.IgnoredEntries = tc.ignored
	assertion.RequireNoError(t, w.Syncer().Sync(ignorefile.Space, checkout))
	want := append(slices.Clone(tc.want), "!/.git/", "!/.git/**")
	if got := w.Patterns[ignorefile.RepoKey]; !slices.Equal(got, want) {
		t.Fatalf("patterns = %q, want %q", got, want)
	}
}

func TestCollectCheckoutAnchorsNestedPatternsAndSkipsIgnoredDirectories(t *testing.T) {
	tests := []orderCase{
		{
			name:  "parents before children and siblings by name",
			files: map[string]string{".gitignore": "*.log\n", "a/.gitignore": "one\n", "a/b/.gitignore": "two\n", "a-c/.gitignore": "three\n"},
			want:  []string{"*.log", "/a/**/one", "/a/b/**/two", "/a-c/**/three"},
		},
		{
			name:  "a tracked file inside an ignored folder is not read",
			files: map[string]string{".gitignore": "build/\n", "build/deep/.gitignore": "never\n"},
			want:  []string{"build/"},
		},
		{
			name:    "a folder that ignores itself gives its own patterns",
			ignored: []string{"scratch/venv/", "other.txt"},
			files:   map[string]string{".gitignore": "*.log\n", "scratch/venv/.gitignore": "*\n"},
			want:    []string{"*.log", "/scratch/venv/**/*"},
		},
		{
			name:    "a folder git names by its own ignore file gives its patterns too",
			ignored: []string{"scratch/venv/.gitignore", "scratch/venv/lib/", ".gitignore", "other.txt"},
			files:   map[string]string{".gitignore": "*.log\n", "scratch/venv/.gitignore": "*\n"},
			want:    []string{"*.log", "/scratch/venv/**/*"},
		},
		{
			name:    "a folder that only holds ignored files adds nothing",
			ignored: []string{"logs/", "only/"},
			files:   map[string]string{".gitignore": "*.log\n", "logs/a.log": "", "only/venv/.gitignore": "*\n"},
			want:    []string{"*.log"},
		},
		{
			name:    "an ignored folder a pattern covers is not read",
			ignored: []string{"build/", "web/dist/", "web/dist/deeper/", "node_modules/"},
			files: map[string]string{
				".gitignore": "build/\nnode_modules\n", "web/.gitignore": "/dist\n",
				"build/.gitignore": "a\n", "web/dist/.gitignore": "b\n", "web/dist/deeper/.gitignore": "c\n", "node_modules/.gitignore": "d\n",
			},
			want: []string{"build/", "node_modules", "/web/dist"},
		},
		{
			name:    "a folder a negation takes back is read",
			ignored: []string{"keep/"},
			files:   map[string]string{".gitignore": "keep\n!keep\n", "keep/.gitignore": "*\n"},
			want:    []string{"keep", "!keep", "/keep/**/*"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

func TestCollectRepoReadsTheExcludeFileFirst(t *testing.T) {
	w := ignorefile.New()
	w.Files = rooted(map[string]string{".gitignore": "*.log\n", ".git/info/exclude": "secret\n"})
	assertion.RequireNoError(t, w.Syncer().Sync(ignorefile.Space, ignorefile.Repo()))
	if got := w.Patterns[ignorefile.RepoKey]; got[0] != "secret" || got[1] != "*.log" {
		t.Fatalf("patterns = %q", got)
	}
	want := []string{ignorefile.RepoRoot, "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", ":(glob)**/.gitignore", ":(glob).gitmodules"}
	if len(w.Discoveries) != 1 || !slices.Equal(w.Discoveries[0], want) {
		t.Fatalf("discoveries = %q, want %q", w.Discoveries, want)
	}
}

type listedCase struct {
	name   string
	listed string
	want   []string
}

type listed string

func (l listed) Run(
	string,
	...string,
) (
	stdout string,
	err error,
) {
	return string(l), nil
}

func (tc listedCase) run(t *testing.T) {
	w := ignorefile.New()
	w.Files = rooted(map[string]string{".gitignore": "a\n"})
	patterns, err := collect.Collect(w, listed(tc.listed), ignorefile.Repo())
	assertion.RequireNoError(t, err)
	if want := append(slices.Clone(tc.want), "!/.git/", "!/.git/**"); !slices.Equal(patterns, want) {
		t.Fatalf("patterns = %q, want %q", patterns, want)
	}
}

func TestCollectReadsEachListedFileOnce(t *testing.T) {
	tests := []listedCase{
		{name: "an unmerged file is listed once per stage", listed: ".gitignore\x00.gitignore\x00.gitignore\x00", want: []string{"a"}},
		{name: "a listed file that is gone is skipped", listed: ".gitignore\x00gone/.gitignore\x00", want: []string{"a"}},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

func TestCollectReadsAnIgnoredIgnoreFileBeforeTheOnesBelowIt(t *testing.T) {
	w := ignorefile.New()
	w.Files = rooted(map[string]string{"x/.gitignore": "*.log\n", "x/y/.gitignore": "!keep.log\n"})
	checkout := ignorefile.Repo()
	checkout.IgnoredEntries = []string{"x/.gitignore"}
	patterns, err := collect.Collect(w, listed("x/y/.gitignore\x00"), checkout)
	assertion.RequireNoError(t, err)
	want := []string{"/x/**/*.log", "!/x/y/**/keep.log", "!/.git/", "!/.git/**"}
	if !slices.Equal(patterns, want) {
		t.Fatalf("patterns = %q, want %q", patterns, want)
	}
}

func TestCollectCheckoutFailsWhenTheRootCannotBeListed(t *testing.T) {
	boom := errors.New("boom")
	w := ignorefile.New()
	w.ReadErr = boom
	if err := w.Syncer().Sync(ignorefile.Space, listing.Checkout{Root: "/missing"}); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom", err)
	}
}
