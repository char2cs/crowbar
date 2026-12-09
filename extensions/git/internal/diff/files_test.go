package diff_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func commitFile(
	repo *fake.Repo,
	name string,
	content string,
) {
	repo.Write(name, content)
	repo.Git("add", name)
	repo.Git("commit", "--quiet", "-m", name)
}

type filesCase struct {
	name  string
	setup func(repo *fake.Repo)
	want  []diff.Summary
}

func (tc filesCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	tc.setup(repo)
	got, err := diff.New(diff.NewExecGit(repo)).Files(repo.Dir(), base)
	if err != nil {
		t.Fatalf("files: %v", err)
	}
	if !slices.Equal(got, tc.want) {
		t.Fatalf("files = %+v, want %+v", got, tc.want)
	}
}

func TestFiles(t *testing.T) {
	cases := []filesCase{
		{
			name:  "committed addition",
			setup: func(repo *fake.Repo) { commitFile(repo, "b.txt", "1\n2\n3\n") },
			want:  []diff.Summary{{Path: "b.txt", Status: diff.StatusAdded, Additions: 3}},
		},
		{
			name: "staged modification",
			setup: func(repo *fake.Repo) {
				repo.Write("a.txt", "a\nb\n")
				repo.Git("add", "a.txt")
			},
			want: []diff.Summary{{Path: "a.txt", Status: diff.StatusModified, Additions: 1, Uncommitted: true, Staged: true}},
		},
		{
			name: "unstaged modification and untracked file",
			setup: func(repo *fake.Repo) {
				repo.Write("a.txt", "x\n")
				repo.Write("new.txt", "n\n")
			},
			want: []diff.Summary{
				{Path: "a.txt", Status: diff.StatusModified, Additions: 1, Deletions: 1, Uncommitted: true},
				{Path: "new.txt", Status: diff.StatusUntracked, Uncommitted: true},
			},
		},
		{
			name:  "staged rename",
			setup: func(repo *fake.Repo) { repo.Git("mv", "a.txt", "b.txt") },
			want: []diff.Summary{{
				Path: "b.txt", OldPath: "a.txt", Status: diff.StatusRenamed, Uncommitted: true, Staged: true,
			}},
		},
		{
			name:  "staged deletion",
			setup: func(repo *fake.Repo) { repo.Git("rm", "--quiet", "a.txt") },
			want: []diff.Summary{
				{Path: "a.txt", Status: diff.StatusDeleted, Deletions: 1, Uncommitted: true, Staged: true},
			},
		},
		{
			name:  "binary file counts as minus one",
			setup: func(repo *fake.Repo) { commitFile(repo, "img.bin", "\x00\x01\x02") },
			want:  []diff.Summary{{Path: "img.bin", Status: diff.StatusAdded, Additions: -1, Deletions: -1}},
		},
		{
			name:  "path with a space",
			setup: func(repo *fake.Repo) { repo.Write("my file.txt", "x\n") },
			want:  []diff.Summary{{Path: "my file.txt", Status: diff.StatusUntracked, Uncommitted: true}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRangeFilesIgnoresTheWorkingTree(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	commitFile(repo, "b.txt", "1\n2\n")
	repo.Write("a.txt", "dirty\n")
	repo.Write("untracked.txt", "u\n")
	got, err := diff.New(diff.NewExecGit(repo)).RangeFiles(repo.Dir(), base+"..HEAD")
	if err != nil {
		t.Fatalf("range files: %v", err)
	}
	want := []diff.Summary{{Path: "b.txt", Status: diff.StatusAdded, Additions: 2}}
	if !slices.Equal(got, want) {
		t.Fatalf("range files = %+v, want %+v", got, want)
	}
}
