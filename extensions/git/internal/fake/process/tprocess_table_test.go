package process_test

import (
	"testing"

	"go.bytecodealliance.org/cm"

	witprocess "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/process"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakeprocess "github.com/char2cs/crowbar/extensions/git/internal/fake/process"
)

type runCase struct {
	name     string
	inject   bool
	args     []string
	wantExit int32
	wantErr  bool
}

func (tc runCase) run(t *testing.T) {
	faults := fault.NewFaults()
	if tc.inject {
		faults.Inject(fault.CallProcessRun, fault.NewError(fault.KindUnavailable, "down"), 1)
	}
	table := fakeprocess.Table(fakeprocess.NewExec(faults, t.TempDir()))
	started := table.Run(witprocess.Command{Template: "sh", Args: cm.ToList(tc.args)})
	expect.Equal(t, started.Err() != nil, tc.wantErr)
	if tc.wantErr {
		return
	}
	waited := table.Wait(*started.OK())
	expect.Equal(t, *waited.OK(), tc.wantExit)
}

func TestTableRunsWaitsAndReportsFaults(t *testing.T) {
	cases := []runCase{
		{name: "exit code reaches wait", args: []string{"-c", "exit 3"}, wantExit: 3},
		{name: "injected fault fails the run", inject: true, args: []string{"-c", "true"}, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
