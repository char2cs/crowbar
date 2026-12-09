package diff_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

type staleCase struct {
	name   string
	commit func(repo *fake.Repo)
	edit   func(repo *fake.Repo)
	path   string
	want   int
}

func (tc staleCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	tc.commit(repo)
	reader := diff.New(diff.NewExecGit(repo))
	if _, err := reader.Files(repo.Dir(), base); err != nil {
		t.Fatalf("first files: %v", err)
	}
	tc.edit(repo)
	files, err := reader.Files(repo.Dir(), base)
	if err != nil {
		t.Fatalf("second files: %v", err)
	}
	for _, file := range files {
		if file.Path == tc.path && file.Additions == tc.want {
			return
		}
	}
	t.Fatalf("files = %+v, want %s with %d additions", files, tc.path, tc.want)
}

func TestFilesRecountFilesTheCachedCountsCannotAnswer(t *testing.T) {
	cases := []staleCase{
		{
			name:   "file edited after the committed counts were cached",
			commit: func(repo *fake.Repo) { commitFile(repo, "b.txt", "1\n2\n") },
			edit:   func(repo *fake.Repo) { repo.Write("b.txt", "1\n2\n3\n4\n5\n") },
			path:   "b.txt",
			want:   5,
		},
		{
			name:   "file whose name git would quote",
			commit: func(repo *fake.Repo) { commitFile(repo, "é.txt", "1\n2\n") },
			edit:   func(repo *fake.Repo) {},
			path:   "é.txt",
			want:   2,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
