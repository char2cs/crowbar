package script_test

import (
	"errors"
	"io/fs"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/script"
)

type presenceCase struct {
	name     string
	existing []string
	path     string
	wantErr  error
}

func (tc presenceCase) run(t *testing.T) {
	git := script.New(script.Script{Existing: tc.existing})
	if _, err := git.Stat(tc.path); !errors.Is(err, tc.wantErr) {
		t.Fatalf("Stat err = %v, want %v", err, tc.wantErr)
	}
}

func TestStatKnowsTheScriptedGitDirectoryEntries(t *testing.T) {
	cases := []presenceCase{
		{name: "present", existing: []string{"MERGE_HEAD"}, path: "/repo/.git/MERGE_HEAD"},
		{name: "absent", path: "/repo/.git/MERGE_HEAD", wantErr: fs.ErrNotExist},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestCannedResultsFail(t *testing.T) {
	if script.Boom().ExitCode == 0 || script.CannotAbort().ExitCode == 0 {
		t.Fatal("canned failures must be non-zero")
	}
}
