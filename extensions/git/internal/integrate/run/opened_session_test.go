package run_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/run"
	"github.com/char2cs/crowbar/extensions/git/tests/integration"
)

type treeCase struct {
	name    string
	fault   string
	wantErr bool
}

func (tc treeCase) run(t *testing.T) {
	w := integration.NewWorld()
	if tc.fault != "" {
		w.Fail(tc.fault, integration.ErrBoom)
	}
	session := run.New(w.Deps())
	folders, err := session.Tree("space-1")
	failed := errors.Is(err, integration.ErrBoom) != tc.wantErr || (err == nil && len(folders) == 0)
	if failed {
		t.Fatalf("folders = %d, err = %v", len(folders), err)
	}
}

func TestSessionLoadsTheFolderTree(t *testing.T) {
	cases := []treeCase{
		{name: "loaded"},
		{name: "listing fails", fault: "list", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestSessionKeepsItsDeps(t *testing.T) {
	deps := integration.NewWorld().Deps()
	if run.New(deps).Deps().Folders == nil {
		t.Fatal("deps lost")
	}
}
