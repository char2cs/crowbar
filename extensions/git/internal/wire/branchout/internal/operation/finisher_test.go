package operation_test

import (
	"testing"

	branchop "github.com/char2cs/crowbar/extensions/git/internal/branchout/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/operation"
)

type finishCase struct {
	name          string
	failure       string
	wantSucceeded bool
}

func (tc finishCase) finish(started branchop.Operation) error {
	if tc.failure != "" {
		return started.Fail(tc.failure)
	}
	return started.Succeed()
}

func (tc finishCase) run() func(t *testing.T) {
	return func(t *testing.T) {
		host := fake.NewHost(t.TempDir())
		started, err := operation.New(hostSource{host: host}).Start("k", "l", nil, nil)
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		if err = tc.finish(started); err != nil {
			t.Fatalf("finish: %v", err)
		}
		outcome, finished := host.Operations.Started()[0].Result()
		if got := [3]any{finished, outcome.Succeeded, outcome.Text}; got != [3]any{true, tc.wantSucceeded, tc.failure} {
			t.Fatalf("outcome = %v", got)
		}
		if err = tc.finish(started); err == nil {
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
