package blocker_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/change/blocker"
	"github.com/char2cs/crowbar/extensions/git/internal/change/folder"
)

type obstaclesReasonCase struct {
	name string
	in   blocker.Obstacles
	want string
}

func (tc obstaclesReasonCase) run(t *testing.T) {
	got := tc.in.Reason()
	if got == nil || *got != tc.want {
		t.Fatalf("Reason = %v, want %q", got, tc.want)
	}
}

func TestObstaclesReason(t *testing.T) {
	parent := folder.Ancestor{Folder: folder.Folder{Branch: "main"}, Found: true}
	tests := []obstaclesReasonCase{
		{name: "nothing to merge", in: blocker.Obstacles{Parent: parent}, want: "Nothing to merge yet — this branch has no changes."},
		{name: "one uncommitted", in: blocker.Obstacles{Changed: true, Uncommitted: 1, Parent: parent}, want: "1 uncommitted change — commit them first."},
		{name: "many uncommitted", in: blocker.Obstacles{Changed: true, Uncommitted: 2, Parent: parent}, want: "2 uncommitted changes — commit them first."},
		{name: "no parent", in: blocker.Obstacles{Changed: true}, want: "This branch has no parent to merge into."},
		{name: "conflicts", in: blocker.Obstacles{Changed: true, Conflicted: true, Parent: parent}, want: "Conflicts with main — resolve them first."},
		{name: "protected", in: blocker.Obstacles{Changed: true, Parent: folder.Ancestor{Folder: folder.Folder{Branch: "main", Locked: true}, Found: true}}, want: "main is protected — open a pull request instead."},
		{name: "open threads", in: blocker.Obstacles{Changed: true, OpenThreads: 2, Parent: parent}, want: "2 open threads must be resolved before merging."},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestObstaclesReasonIsNilWhenMergeable(t *testing.T) {
	parent := folder.Ancestor{Folder: folder.Folder{Branch: "main"}, Found: true}
	if got := (blocker.Obstacles{Changed: true, Parent: parent}).Reason(); got != nil {
		t.Fatalf("Reason = %q", *got)
	}
}
