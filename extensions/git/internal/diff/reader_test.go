package diff_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff"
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
	want := []diff.FileOutline{{Path: "b.txt", Hunks: []diff.HunkShape{{NewStart: 1, NewLines: 1}}}}
	if !reflect.DeepEqual(second, want) {
		t.Fatalf("outline = %+v, want %+v", second, want)
	}
}
