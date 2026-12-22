package process_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/spawn"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/pair"
	domainprocess "github.com/char2cs/crowbar/extensions/git/internal/fake/process"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/process"
)

type commandCase struct {
	name string
	cmd  spawn.Command
	want domainprocess.Command
}

func (tc commandCase) run(t *testing.T) {
	table := newTable(fault.NewFaults())
	if _, err := process.New(table.imports()).Run(tc.cmd); err != nil {
		t.Fatal(err)
	}
	got := table.exec.Commands()
	if len(got) != 1 || !reflect.DeepEqual(got[0], tc.want) {
		t.Fatalf("got %+v, want %+v", got, tc.want)
	}
}

func TestRunSendsTheCommandToTheHost(t *testing.T) {
	fiveSeconds := uint32(5000)
	cases := []commandCase{
		{
			name: "full command",
			cmd: spawn.Command{
				Template: "sh", Args: []string{"-c", "cat"}, Cwd: "/", Stdin: []byte("in"),
				Env: []spawn.Pair{{Key: "A", Value: "b"}}, TimeoutMs: 5000,
			},
			want: domainprocess.Command{
				Template: "sh", Args: []string{"-c", "cat"}, Cwd: "/", Stdin: []byte("in"),
				Env: []pair.Pair{{Key: "A", Value: "b"}}, TimeoutMs: &fiveSeconds,
			},
		},
		{
			name: "no stdin, env or timeout",
			cmd:  spawn.Command{Template: "sh", Args: []string{"-c", "exit 0"}, Cwd: "/"},
			want: domainprocess.Command{Template: "sh", Args: []string{"-c", "exit 0"}, Cwd: "/"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRunReportsTheDeadlineAsTimeout(t *testing.T) {
	table := newTable(fault.NewFaults())
	_, err := process.New(table.imports()).Run(spawn.Command{Template: "sh", Args: []string{"-c", "while :; do :; done"}, Cwd: "/", TimeoutMs: 50})
	requireKind(t, err, problem.KindTimeout)
}

type errorCase struct {
	name    string
	failure fault.Error
	want    problem.Error
}

func (tc errorCase) run(t *testing.T) {
	faults := fault.NewFaults()
	faults.Inject(fault.CallProcessRun, tc.failure, 1)
	_, err := process.New(newTable(faults).imports()).Run(spawn.Command{Template: "sh"})
	var got problem.Error
	if !errors.As(err, &got) || got != tc.want {
		t.Fatalf("got %v, want %+v", err, tc.want)
	}
}

func TestHostErrorsMapToGuestKinds(t *testing.T) {
	cases := []errorCase{
		{"refused", fault.NewError(fault.KindDeniedRefused, "no grant"), problem.Refused("no grant")},
		{"needs approval", fault.NewError(fault.KindDeniedNeedsApproval, "process:git"), problem.Error{Kind: problem.KindNeedsApproval, Message: "process:git"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
