package lifecycle_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/lifecycle"
)

type treeCase struct {
	name    string
	fault   string
	wantErr bool
}

func (tc treeCase) run(t *testing.T) {
	w := fake.NewWorld()
	if tc.fault != "" {
		w.Fail(tc.fault, fake.ErrBoom)
	}
	session := lifecycle.NewSession(w.Deps())
	folders, err := session.Tree("space-1")
	failed := errors.Is(err, fake.ErrBoom) != tc.wantErr || (err == nil && len(folders) == 0)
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
	deps := fake.NewWorld().Deps()
	if lifecycle.NewSession(deps).Deps().Folders == nil {
		t.Fatal("deps lost")
	}
}
