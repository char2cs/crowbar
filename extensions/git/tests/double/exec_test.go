package double_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
	"github.com/char2cs/crowbar/extensions/git/tests/double"
)

type execRunCase struct {
	name       string
	script     func(*double.Exec)
	wantOut    run.Output
	wantErr    bool
	wantCalled int
}

func TestExecRun(t *testing.T) {
	call := run.Call{Tool: "gh", Args: []string{"auth", "status"}}
	tests := []execRunCase{
		{name: "unscripted call fails", script: func(*double.Exec) {}, wantErr: true, wantCalled: 1},
		{
			name:       "ok replies with stdout",
			script:     func(e *double.Exec) { e.Ok("gh auth status", "yes") },
			wantOut:    run.Output{Stdout: "yes"},
			wantCalled: 1,
		},
		{
			name:       "exit replies with stderr and code",
			script:     func(e *double.Exec) { e.Exit("gh auth status", "no") },
			wantOut:    run.Output{Stderr: "no", ExitCode: 1},
			wantCalled: 1,
		},
		{
			name: "missing wins over a reply",
			script: func(e *double.Exec) {
				e.Ok("gh auth status", "yes")
				e.Missing("gh auth status")
			},
			wantErr:    true,
			wantCalled: 1,
		},
	}
	verify := func(
		t *testing.T,
		tc execRunCase,
	) {
		t.Helper()
		exec := double.NewExec()
		tc.script(exec)
		out, err := exec.Run(call)
		failed := (err != nil) != tc.wantErr || out.Stdout != tc.wantOut.Stdout || out.Stderr != tc.wantOut.Stderr || out.ExitCode != tc.wantOut.ExitCode
		if failed {
			t.Fatalf("Run = %+v, %v", out, err)
		}
		if got := exec.Count("gh auth status"); got != tc.wantCalled {
			t.Fatalf("Count = %d, want %d", got, tc.wantCalled)
		}
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			verify(t, tc)
		})
	}
}

type execKeyOfCase struct {
	name string
	call run.Call
	want string
}

func (tc execKeyOfCase) run(t *testing.T) {
	if got := double.KeyOf(tc.call); got != tc.want {
		t.Fatalf("KeyOf = %q, want %q", got, tc.want)
	}
}

func TestExecKeyOf(t *testing.T) {
	tests := []execKeyOfCase{
		{name: "tool only", call: run.Call{Tool: "git"}, want: "git "},
		{name: "tool and args", call: run.Call{Tool: "git", Args: []string{"remote", "get-url"}}, want: "git remote get-url"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
