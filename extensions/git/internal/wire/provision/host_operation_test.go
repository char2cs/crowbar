package provision_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/provision"
)

type finishCase struct {
	name string
	run  func(operation provision.Operation) error
	want operation.Outcome
}

func (c finishCase) check(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	operation, err := wire.NewDeps(wire.Ports{Operations: operationPort(host)}).Operations.Start("git.worktree-add", "Creating", nil, nil)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	operation.SaveState("{}")
	if err = c.run(operation); err != nil {
		t.Fatalf("finish: %v", err)
	}
	started := host.Operations.Started()[0]
	state, saved := started.SavedState()
	outcome, finished := started.Result()
	if !saved || state != "{}" {
		t.Fatalf("state = %q saved %v", state, saved)
	}
	if !finished || outcome != c.want {
		t.Fatalf("outcome = %+v finished %v, want %+v", outcome, finished, c.want)
	}
}

func TestHostOperationFinishesWithTheOutcome(t *testing.T) {
	cases := []finishCase{
		{name: "succeed", run: func(o provision.Operation) error { return o.Succeed() }, want: operation.Outcome{Succeeded: true}},
		{name: "fail", run: func(o provision.Operation) error { return o.Fail("no space") }, want: operation.Outcome{Text: "no space"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
