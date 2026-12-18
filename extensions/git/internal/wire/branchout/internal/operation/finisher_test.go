package operation_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/rig"
)

type finishCase struct {
	name          string
	failure       string
	wantSucceeded bool
}

func (tc finishCase) finish(operation branchout.Operation) error {
	if tc.failure != "" {
		return operation.Fail(tc.failure)
	}
	return operation.Succeed()
}

func (tc finishCase) run() func(t *testing.T) {
	return func(t *testing.T) {
		r := rig.New(t)
		operation, err := r.Deps().Operations.Start("k", "l", nil, nil)
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		if err = tc.finish(operation); err != nil {
			t.Fatalf("finish: %v", err)
		}
		outcome, finished := r.Host.Operations.Started()[0].Result()
		rig.RequireEqual(t, [3]any{finished, outcome.Succeeded, outcome.Text}, [3]any{true, tc.wantSucceeded, tc.failure})
		if err = tc.finish(operation); err == nil {
			t.Fatal("a second finish succeeded")
		}
	}
}

func TestFinisherFinishesTheHostOperationOnce(t *testing.T) {
	cases := []finishCase{
		{name: "succeed", wantSucceeded: true},
		{name: "fail", failure: "nope"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run())
	}
}
