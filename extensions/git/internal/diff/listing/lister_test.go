package listing_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/listing"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
)

const (
	head      = "HEAD"
	wholeDiff = 1000
)

type scene struct {
	repo   *fake.Repo
	base   string
	lister listing.Lister
}

func newScene(
	t *testing.T,
	setup func(repo *fake.Repo),
) scene {
	t.Helper()
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", head)
	setup(repo)
	return scene{repo: repo, base: base, lister: listing.New(listing.NewRepoGit(repo))}
}

func (s scene) page(
	t *testing.T,
	from scan.Position,
	limit int,
) scan.Page {
	t.Helper()
	page, err := s.lister.Page(s.repo.Dir(), s.base, from, limit)
	listing.RequireNoError(t, err)
	return page
}

func linesOf(files []scan.ChangedFile) (lines []string) {
	for _, file := range files {
		lines = append(lines, fmt.Sprintf("%s %s %s +%d -%d", file.Status, file.OldPath, file.Path, file.Additions, file.Deletions))
	}
	return lines
}

func commitAll(repo *fake.Repo) {
	repo.Git("add", "--all")
	repo.Git("commit", "--quiet", "-m", "more")
}

func changeEverything(repo *fake.Repo) {
	repo.Write("dir/old.txt", strings.Repeat("a line that stays\n", 9))
	repo.Write("gone.txt", "x\ny\n")
	repo.Write("my file.txt", "1\n")
	repo.Write("é.txt", "1\n")
	commitAll(repo)
}

func afterBase(repo *fake.Repo) {
	repo.Git("mv", "dir/old.txt", "dir/renamed.txt")
	repo.Git("rm", "--quiet", "gone.txt")
	repo.Write("a.txt", "a\nb\n")
	repo.Write("my file.txt", "1\n2\n")
	repo.Write("é.txt", "2\n")
	commitAll(repo)
	repo.Write("a.txt", "a\nb\nc\n")
	repo.Write("logo.png", "\x00\x01")
	repo.Git("add", "logo.png")
	repo.Write("new/text.txt", "n\n")
	repo.Write("new/image.png", "\x00\x01")
}

func everyChange(t *testing.T) scene {
	t.Helper()
	built := newScene(t, changeEverything)
	built.base = built.repo.Git("rev-parse", head)
	afterBase(built.repo)
	return built
}

func everyLine() []string {
	return []string{
		"modified  a.txt +2 -0",
		"renamed dir/old.txt dir/renamed.txt +0 -0",
		"deleted  gone.txt +0 -2",
		"added  logo.png +-1 --1",
		"modified  my file.txt +1 -0",
		"modified  é.txt +1 -1",
		"untracked  new/image.png +-1 --1",
		"untracked  new/text.txt +1 -0",
	}
}

func TestThePagesTogetherAreTheWholeListWhateverTheirSize(t *testing.T) {
	built := everyChange(t)
	for _, limit := range []int{1, 2, 3, 6, wholeDiff} {
		if got := built.everyPage(t, limit); !slices.Equal(got, everyLine()) {
			t.Fatalf("files of pages of %d = %s, want %s", limit, strings.Join(got, "\n"), strings.Join(everyLine(), "\n"))
		}
	}
}

func (s scene) everyPage(
	t *testing.T,
	limit int,
) (
	lines []string,
) {
	t.Helper()
	from := &scan.Position{}
	for from != nil {
		page := s.page(t, *from, limit)
		if len(page.Files) > limit {
			t.Fatalf("a page of %d holds %d files", limit, len(page.Files))
		}
		lines = append(lines, linesOf(page.Files)...)
		from = page.Next
	}
	return lines
}

type userConfigCase struct {
	key   string
	value string
}

func (tc userConfigCase) run(t *testing.T) {
	built := everyChange(t)
	built.repo.Git("config", tc.key, tc.value)
	if got := built.everyPage(t, 2); !slices.Equal(got, everyLine()) {
		t.Fatalf("files = %s", strings.Join(got, "\n"))
	}
}

func TestTheUsersDiffSettingsDoNotChangeTheList(t *testing.T) {
	cases := []userConfigCase{
		{key: "diff.noprefix", value: "true"},
		{key: "diff.mnemonicPrefix", value: "true"},
		{key: "color.ui", value: "always"},
		{key: "diff.external", value: "false"},
		{key: "diff.renames", value: "false"},
		{key: "core.quotePath", value: "false"},
	}
	for _, tc := range cases {
		t.Run(tc.key, tc.run)
	}
}

func TestACommitListsOnlyWhatItChanged(t *testing.T) {
	built := everyChange(t)
	page, err := built.lister.Page(built.repo.Dir(), "HEAD^..HEAD", scan.Position{}, wholeDiff)
	listing.RequireNoError(t, err)
	want := []string{
		"modified  a.txt +1 -0",
		"renamed dir/old.txt dir/renamed.txt +0 -0",
		"deleted  gone.txt +0 -2",
		"modified  my file.txt +1 -0",
		"modified  é.txt +1 -1",
	}
	if got := linesOf(page.Files); !slices.Equal(got, want) || page.Next != nil {
		t.Fatalf("files = %q then %+v, want %q", got, page.Next, want)
	}
}

type goneCase struct {
	name string
	from scan.Position
	want []string
}

func (tc goneCase) run(t *testing.T) {
	built := newScene(t, func(repo *fake.Repo) {
		repo.Write("b.txt", "1\n")
		repo.Write("d.txt", "1\n")
		commitAll(repo)
		repo.Write("f.txt", "1\n")
		repo.Write("h.txt", "1\n")
	})
	if got := linesOf(built.page(t, tc.from, wholeDiff).Files); !slices.Equal(got, tc.want) {
		t.Fatalf("files = %q, want %q", got, tc.want)
	}
}

func TestAListGoesOnWhenTheFileItStoppedAtIsGone(t *testing.T) {
	const second, third, fourth = "added  d.txt +1 -0", "untracked  f.txt +1 -0", "untracked  h.txt +1 -0"
	cases := []goneCase{
		{name: "between two files", from: scan.Position{Path: "c.txt"}, want: []string{second, third, fourth}},
		{name: "after the last tracked file", from: scan.Position{Path: "e.txt"}, want: []string{third, fourth}},
		{name: "between two untracked files", from: scan.Position{Path: "g.txt", Untracked: true}, want: []string{fourth}},
		{name: "after everything", from: scan.Position{Path: "z.txt", Untracked: true}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestANewFileHasTheSameLinesInTheListAsReadAlone(t *testing.T) {
	built := newScene(t, func(repo *fake.Repo) {
		repo.Git("config", "submodule.recurse", "true")
		repo.Git("config", "color.ui", "always")
		repo.Git("config", "grep.lineNumber", "true")
		repo.Write("new/a file.txt", "1\n\n3\n")
		repo.Write("new/empty.txt", "")
		repo.Write("new/open.txt", "1\n2")
		repo.Write("new/é.txt", "1\r\n2\r\n")
	})
	files := built.page(t, scan.Position{}, wholeDiff).Files
	want := []string{"untracked  new/a file.txt +3 -0", "untracked  new/empty.txt +0 -0", "untracked  new/open.txt +2 -0", "untracked  new/é.txt +2 -0"}
	if got := linesOf(files); !slices.Equal(got, want) {
		t.Fatalf("files = %q, want %q", got, want)
	}
	for _, listed := range files {
		alone, _, err := built.lister.File(built.repo.Dir(), built.base, listed.Path)
		listing.RequireNoError(t, err)
		if alone.Additions != listed.Additions {
			t.Fatalf("%s has %d lines alone, want %d", listed.Path, alone.Additions, listed.Additions)
		}
	}
}

type failureCase struct {
	name string
	git  *listing.RepoGit
	want string
}

func (tc failureCase) run(t *testing.T) {
	lister := listing.New(tc.git)
	_, pageErr := lister.Page("/r", "base", scan.Position{}, 1)
	_, newErr := lister.Page("/r", "base", scan.Position{Untracked: true}, 1)
	_, laterErr := lister.Page("/r", "base", scan.Position{Path: "x"}, 1)
	_, _, windowErr := lister.Window("/r", "base", 0, 1)
	_, _, fileErr := lister.File("/r", "base", "x")
	for _, err := range []error{pageErr, newErr, laterErr, windowErr, fileErr} {
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("err = %v, want %q", err, tc.want)
		}
	}
}

func TestAListFailsWithWhatGitSaid(t *testing.T) {
	cases := []failureCase{
		{name: "git does not start", git: &listing.RepoGit{Broken: errors.New("spawn")}, want: "spawn"},
		{name: "git refuses", git: &listing.RepoGit{Refused: cli.Result{ExitCode: 128, Stderr: "fatal: bad"}}, want: "fatal: bad"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
