package folder_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/change/folder"
)

func TestAncestorBranchAndBase(t *testing.T) {
	main := "main"
	tests := []struct {
		name       string
		ancestor   folder.Ancestor
		wantBranch *string
		wantBase   string
	}{
		{name: "found", ancestor: folder.Ancestor{Folder: folder.Folder{Branch: "main"}, Found: true}, wantBranch: &main, wantBase: "main"},
		{name: "missing", ancestor: folder.Ancestor{Folder: folder.Folder{Branch: "main"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			branch := tc.ancestor.Branch()
			if (branch == nil) != (tc.wantBranch == nil) || (branch != nil && *branch != *tc.wantBranch) {
				t.Fatalf("Branch = %v, want %v", branch, tc.wantBranch)
			}
			if got := tc.ancestor.Base(); got != tc.wantBase {
				t.Fatalf("Base = %q, want %q", got, tc.wantBase)
			}
		})
	}
}
