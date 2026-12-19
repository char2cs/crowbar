package diff_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func countCalls(
	calls []string,
	fragment string,
) (matched int) {
	for _, call := range calls {
		if strings.Contains(call, fragment) {
			matched++
		}
	}
	return matched
}

type cachingCase struct {
	name     string
	fragment string
	read     read
	suffix   string
	mutate   func(repo *fake.Repo)
	want     int
}

func (tc cachingCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	commitFile(repo, "b.txt", "1\n")
	git := diff.NewRecordingGit(diff.NewExecGit(repo))
	reader := diff.New(git)
	for range 2 {
		if err := tc.read(reader, repo.Dir(), base+tc.suffix); err != nil {
			t.Fatalf("read: %v", err)
		}
		if tc.mutate != nil {
			tc.mutate(repo)
		}
	}
	if got := countCalls(git.Calls(), tc.fragment); got != tc.want {
		t.Fatalf("%q ran %d times, want %d (calls %v)", tc.fragment, got, tc.want, git.Calls())
	}
}

func TestReaderCachesReadsOfACleanTree(t *testing.T) {
	cases := []cachingCase{
		{name: "committed counts of a clean tree", fragment: "--numstat", read: readFiles, want: 1},
		{name: "outline of a clean tree", fragment: "diff -M -U3", read: readOutline, want: 1},
		{name: "outline of a commit range", fragment: "diff -M -U3", read: readRangeOutline, suffix: "..HEAD", want: 1},
		{
			name:     "outline of a dirty tree is read again",
			fragment: "diff -M -U3",
			read:     readOutline,
			mutate:   func(repo *fake.Repo) { repo.Write("b.txt", "changed\n") },
			want:     2,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestReaderCachedOutlineIsNotSharedWithCallers(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	commitFile(repo, "b.txt", "1\n")
	reader := diff.New(diff.NewExecGit(repo))
	first, err := reader.RangeOutline(repo.Dir(), base+"..HEAD")
	if err != nil {
		t.Fatalf("outline: %v", err)
	}
	first[0].Path = "tampered"
	second, err := reader.RangeOutline(repo.Dir(), base+"..HEAD")
	if err != nil {
		t.Fatalf("outline again: %v", err)
	}
	want := []scan.FileOutline{{Path: "b.txt", Hunks: []scan.HunkShape{{NewStart: 1, NewLines: 1}}}}
	if !reflect.DeepEqual(second, want) {
		t.Fatalf("outline = %+v, want %+v", second, want)
	}
}

const cacheCapacity = 32

type evictionCase struct {
	name string
	ref  string
	want int
}

func (tc evictionCase) run(t *testing.T) {
	git := diff.NewFixedGit(cli.Result{})
	reader := diff.New(git)
	for i := 0; i <= cacheCapacity; i++ {
		if _, err := reader.RangeOutline("/repo", fmt.Sprintf("ref%d", i)); err != nil {
			t.Fatalf("outline %d: %v", i, err)
		}
	}
	before := len(git.Calls())
	if _, err := reader.RangeOutline("/repo", tc.ref); err != nil {
		t.Fatalf("outline: %v", err)
	}
	if got := len(git.Calls()) - before; got != tc.want {
		t.Fatalf("git ran %d times, want %d", got, tc.want)
	}
}

func TestCacheEvictsTheOldestEntryPastItsCapacity(t *testing.T) {
	cases := []evictionCase{
		{name: "newest entry is kept", ref: fmt.Sprintf("ref%d", cacheCapacity), want: 0},
		{name: "oldest entry is read again", ref: "ref0", want: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestCacheDoesNotKeepFailedReads(t *testing.T) {
	git := diff.NewFixedGit(cli.Result{ExitCode: 128, Stderr: "bad"})
	reader := diff.New(git)
	for range 2 {
		if _, err := reader.RangeOutline("/repo", "ref"); err == nil {
			t.Fatal("outline succeeded on a failing diff")
		}
	}
	if got := len(git.Calls()); got != 2 {
		t.Fatalf("git ran %d times, want 2", got)
	}
}
