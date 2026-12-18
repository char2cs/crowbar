package process_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/process"
)

type commandCase struct {
	name string
	cmd  cli.Command
	want fake.Command
}

func (tc commandCase) run(t *testing.T) {
	table := newTable(fake.NewFaults())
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
			cmd: cli.Command{
				Template: "sh", Args: []string{"-c", "cat"}, Cwd: "/", Stdin: []byte("in"),
				Env: []cli.Pair{{Key: "A", Value: "b"}}, TimeoutMs: 5000,
			},
			want: fake.Command{
				Template: "sh", Args: []string{"-c", "cat"}, Cwd: "/", Stdin: []byte("in"),
				Env: []fake.Pair{{Key: "A", Value: "b"}}, TimeoutMs: &fiveSeconds,
			},
		},
		{
			name: "no stdin, env or timeout",
			cmd:  cli.Command{Template: "sh", Args: []string{"-c", "exit 0"}, Cwd: "/"},
			want: fake.Command{Template: "sh", Args: []string{"-c", "exit 0"}, Cwd: "/"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRunReportsTheDeadlineAsTimeout(t *testing.T) {
	table := newTable(fake.NewFaults())
	_, err := process.New(table.imports()).Run(cli.Command{Template: "sh", Args: []string{"-c", "while :; do :; done"}, Cwd: "/", TimeoutMs: 50})
	requireKind(t, err, problem.KindTimeout)
}

type errorCase struct {
	name    string
	failure fake.Error
	want    problem.Error
}

func (tc errorCase) run(t *testing.T) {
	faults := fake.NewFaults()
	faults.Inject(fake.CallProcessRun, tc.failure, 1)
	_, err := process.New(newTable(faults).imports()).Run(cli.Command{Template: "sh"})
	var got problem.Error
	if !errors.As(err, &got) || got != tc.want {
		t.Fatalf("got %v, want %+v", err, tc.want)
	}
}

func TestHostErrorsMapToGuestKinds(t *testing.T) {
	cases := []errorCase{
		{"refused", fake.NewError(fake.KindDeniedRefused, "no grant"), problem.Refused("no grant")},
		{"needs approval", fake.NewError(fake.KindDeniedNeedsApproval, "process:git"), problem.NeedsApproval("process:git")},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
