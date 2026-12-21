package host_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig/host"
)

type finishCase struct {
	name          string
	finish        func(o host.Operation) error
	wantSucceeded bool
}

func (tc finishCase) run(t *testing.T) {
	world := fake.NewHost(t.TempDir())
	started, err := world.Operations.Start("provision", "Creating", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	operation := host.Operation{Started: started}
	operation.SaveState("state-1")
	if err := tc.finish(operation); err != nil {
		t.Fatal(err)
	}
	if outcome, finished := started.Result(); !finished || outcome.Succeeded != tc.wantSucceeded {
		t.Fatalf("outcome = %+v", outcome)
	}
}

func TestOperationFinishesWithTheOutcome(t *testing.T) {
	cases := []finishCase{
		{name: "succeed", finish: func(o host.Operation) error { return o.Succeed() }, wantSucceeded: true},
		{name: "fail", finish: func(o host.Operation) error { return o.Fail("boom") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
