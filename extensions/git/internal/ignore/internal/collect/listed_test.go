package collect_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/ignorefile"
)

type repositoryCase struct {
	name      string
	untracked []string
	files     map[string]string
	modules   string
	want      []string
	commands  int
}

func (tc repositoryCase) run(t *testing.T) {
	w := ignorefile.New()
	w.Files = rooted(tc.files)
	w.Submodules = tc.modules
	checkout := ignorefile.Repo()
	checkout.UntrackedEntries = tc.untracked
	assertion.RequireNoError(t, w.Syncer().Sync(ignorefile.Space, checkout))
	want := append(slices.Clone(tc.want), "!/.git/", "!/.git/**")
	if got := w.Patterns[ignorefile.RepoKey]; !slices.Equal(got, want) {
		t.Fatalf("patterns = %q, want %q", got, want)
	}
	if len(w.Discoveries) != tc.commands {
		t.Fatalf("commands = %q, want %d", w.Discoveries, tc.commands)
	}
}

func TestCollectReadsTheIgnoreFilesOfOtherRepositoriesInside(t *testing.T) {
	tests := []repositoryCase{
		{
			name:     "no submodule costs one command",
			files:    map[string]string{".gitignore": "a\n"},
			want:     []string{"a"},
			commands: 1,
		},
		{
			name:     "submodules are listed by a second command",
			files:    map[string]string{".gitignore": "a\n", ".gitmodules": "", "lib/.gitignore": "b\n"},
			modules:  ".gitignore\x00lib/.gitignore\x00",
			want:     []string{"a", "/lib/**/b"},
			commands: 2,
		},
		{
			name:      "an untracked repository is listed from inside",
			untracked: []string{"vendor/", "plain/", "new.go"},
			files:     map[string]string{".gitignore": "a\n", "vendor/.git/HEAD": "ref", "vendor/sub/.gitignore": "c\n", "plain/x": ""},
			want:      []string{"a", "/vendor/sub/**/c"},
			commands:  2,
		},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

func TestCollectReportsAnUntrackedFolderItCannotLookInto(t *testing.T) {
	boom := errors.New("boom")
	w := ignorefile.New()
	w.FileErr = boom
	checkout := ignorefile.Tree()
	checkout.UntrackedEntries = []string{"vendor/"}
	if err := w.Syncer().Sync(ignorefile.Space, checkout); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom", err)
	}
}
