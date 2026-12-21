package operation_test

import (
	"errors"
	"testing"

	hostoperation "github.com/char2cs/crowbar/extensions/git/internal/host/operation"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/discard"
)

const checkedState = `{"kind":"discard","checked":true}`

type finishCase struct {
	name       string
	failure    error
	wantFailed string
}

func checkFinish(
	t *testing.T,
	tc finishCase,
) {
	t.Helper()
	source := &recorder{}
	deps := wire.NewDeps(wire.Ports{Operations: hostoperation.New(source.imports())})
	started, err := deps.Operations.Start("git.discard", "Discard worktree", "f")
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	started.SaveState(checkedState)
	if err = started.Finish(tc.failure); err != nil {
		t.Fatalf("finish: %v", err)
	}
	if len(source.saved) != 1 || source.saved[0] != checkedState {
		t.Fatalf("saved = %v", source.saved)
	}
	failed := source.outcomes[0].Failed()
	if tc.wantFailed == "" {
		if failed != nil {
			t.Fatalf("outcome failed %q, want success", *failed)
		}
		return
	}
	if failed == nil || *failed != tc.wantFailed {
		t.Fatalf("outcome failed = %v, want %q", failed, tc.wantFailed)
	}
}

func TestStartedOperationFinishesWithTheOutcome(t *testing.T) {
	cases := []finishCase{
		{"succeeded", nil, ""},
		{"failed", errBoom, "boom"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { checkFinish(t, tc) })
	}
}

var errBoom = errors.New("boom")
