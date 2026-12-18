package diff_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

type outlineCase struct {
	name  string
	setup func(repo *fake.Repo)
	want  []scan.FileOutline
}

func (tc outlineCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	tc.setup(repo)
	got, err := diff.New(diff.NewExecGit(repo)).Outline(repo.Dir(), base)
	if err != nil {
		t.Fatalf("outline: %v", err)
	}
	if !reflect.DeepEqual(got, tc.want) {
		t.Fatalf("outline = %+v, want %+v", got, tc.want)
	}
}

func TestOutline(t *testing.T) {
	cases := []outlineCase{
		{
			name:  "modified file",
			setup: func(repo *fake.Repo) { repo.Write("a.txt", "a\nb\n") },
			want: []scan.FileOutline{{
				Path: "a.txt", Hunks: []scan.HunkShape{{OldStart: 1, OldLines: 1, NewStart: 1, NewLines: 2}},
			}},
		},
		{
			name:  "committed new file",
			setup: func(repo *fake.Repo) { commitFile(repo, "b.txt", "1\n2\n3\n") },
			want: []scan.FileOutline{{
				Path: "b.txt", Hunks: []scan.HunkShape{{NewStart: 1, NewLines: 3}},
			}},
		},
		{
			name:  "binary file",
			setup: func(repo *fake.Repo) { commitFile(repo, "img.bin", "\x00\x01") },
			want:  []scan.FileOutline{{Path: "img.bin", Hunks: []scan.HunkShape{}, IsBinary: true}},
		},
		{
			name:  "pure rename",
			setup: func(repo *fake.Repo) { repo.Git("mv", "a.txt", "b.txt") },
			want:  []scan.FileOutline{{Path: "b.txt", OldPath: "a.txt", Hunks: []scan.HunkShape{}}},
		},
		{
			name:  "untracked files are not part of the diff",
			setup: func(repo *fake.Repo) { repo.Write("new.txt", "n\n") },
			want:  []scan.FileOutline{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRangeOutlineReadsTheCommittedRange(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	commitFile(repo, "b.txt", "1\n")
	repo.Write("a.txt", "dirty\n")
	got, err := diff.New(diff.NewExecGit(repo)).RangeOutline(repo.Dir(), base+"..HEAD")
	if err != nil {
		t.Fatalf("range outline: %v", err)
	}
	want := []scan.FileOutline{{Path: "b.txt", Hunks: []scan.HunkShape{{NewStart: 1, NewLines: 1}}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("range outline = %+v, want %+v", got, want)
	}
}
