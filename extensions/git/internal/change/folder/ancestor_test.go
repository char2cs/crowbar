package folder_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/change/folder"
)

type ancestorBranchAndBaseCase struct {
	name       string
	ancestor   folder.Ancestor
	wantBranch *string
	wantBase   string
}

func (tc ancestorBranchAndBaseCase) run(t *testing.T) {
	branch := tc.ancestor.Branch()
	failed := (branch == nil) != (tc.wantBranch == nil) || (branch != nil && *branch != *tc.wantBranch)
	if failed {
		t.Fatalf("Branch = %v, want %v", branch, tc.wantBranch)
	}
	if got := tc.ancestor.Base(); got != tc.wantBase {
		t.Fatalf("Base = %q, want %q", got, tc.wantBase)
	}
}

func TestAncestorBranchAndBase(t *testing.T) {
	main := "main"
	tests := []ancestorBranchAndBaseCase{
		{name: "found", ancestor: folder.Ancestor{Folder: folder.Folder{Branch: "main"}, Found: true}, wantBranch: &main, wantBase: "main"},
		{name: "missing", ancestor: folder.Ancestor{Folder: folder.Folder{Branch: "main"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
