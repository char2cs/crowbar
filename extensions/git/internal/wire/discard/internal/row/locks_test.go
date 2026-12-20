package row_test

import (
	"errors"
	"testing"

	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"

	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/discard"
)

type outcomeChecker struct {
	outcome error
}

func (c outcomeChecker) Check(
	owner string,
	operation scope.Operation,
) error {
	return c.outcome
}

type lockedCase struct {
	name    string
	outcome error
	locked  bool
	want    error
}

func (tc lockedCase) run(t *testing.T) {
	const (
		repoKey = "repo:/r"
		wtKey   = "repo:/r/wt:/w"
	)
	source := &folderSource{folders: []spec.Folder{
		folderSpec(repoKey, nil, pointerTo("/r"), "r", spec.PhaseReady),
		folderSpec(wtKey, pointerTo(repoKey), pointerTo("/w"), "w", spec.PhaseReady),
	}}
	deps := wire.NewDeps(wire.Ports{
		Folders:   source,
		Locks:     outcomeChecker{outcome: tc.outcome},
		Worktrees: &worktreeLister{},
		Logger:    &warnings{},
	})
	got, err := deps.Folders.List("space")
	if !errors.Is(err, tc.want) {
		t.Fatalf("err = %v, want %v", err, tc.want)
	}
	if err == nil && got[1].Locked != tc.locked {
		t.Fatalf("locked = %v, want %v", got[1].Locked, tc.locked)
	}
}

func TestLocksReportTheLockedState(t *testing.T) {
	boom := errors.New("boom")
	cases := []lockedCase{
		{"unlocked", nil, false, nil},
		{"locked", veto.RefusedError{Operation: scope.Rename, Reason: "workspace is locked"}, true, nil},
		{"failed", boom, false, boom},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
