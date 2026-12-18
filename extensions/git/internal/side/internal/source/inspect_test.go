package source_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/side/internal/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/side/internal/source"
)

type scriptedGit struct {
	result cli.Result
	err    error
}

func (g scriptedGit) Run(
	_ string,
	_ ...string,
) (
	cli.Result,
	error,
) {
	return g.result, g.err
}

type inspectCase struct {
	name       string
	git        scriptedGit
	wantPres   bool
	wantNotReg bool
	wantErr    bool
}

func (tc inspectCase) run(t *testing.T) {
	present, err := source.Inspect(tc.git, "/r", "a.txt")
	var notRegular fault.NotRegularError
	if errors.As(err, &notRegular) != tc.wantNotReg {
		t.Fatalf("Inspect error = %v, want not-regular %v", err, tc.wantNotReg)
	}
	if (err != nil) != (tc.wantErr || tc.wantNotReg) {
		t.Fatalf("Inspect error = %v, want failure %v", err, tc.wantErr)
	}
	if present != tc.wantPres {
		t.Fatalf("Inspect present = %v, want %v", present, tc.wantPres)
	}
}

func TestInspectClassifiesTheFileGitReports(t *testing.T) {
	cases := []inspectCase{
		{name: "regular file", git: scriptedGit{result: cli.Result{Stdout: ":000000 100644 0000 1111 A\ta.txt\n"}}, wantPres: true},
		{name: "executable file", git: scriptedGit{result: cli.Result{Stdout: ":000000 100755 0000 1111 A\ta.txt\n"}}, wantPres: true},
		{name: "symlink", git: scriptedGit{result: cli.Result{Stdout: ":000000 120000 0000 1111 A\ta.txt\n"}}, wantNotReg: true},
		{name: "absent", git: scriptedGit{result: cli.Result{Stderr: "error: Could not access 'a.txt'", ExitCode: 1}}},
		{name: "directory", git: scriptedGit{result: cli.Result{Stderr: "error: Could not access 'a.txt/null'", ExitCode: 1}}, wantNotReg: true},
		{name: "git failure", git: scriptedGit{result: cli.Result{Stderr: "boom", ExitCode: 128}}, wantErr: true},
		{name: "run failure", git: scriptedGit{err: errors.New("spawn")}, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
