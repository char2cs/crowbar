package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/cli"
)

func writeFixture(
	t *testing.T,
	name string,
	src string,
) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func assertRun(
	t *testing.T,
	args []string,
	wantCode int,
	wantOutput string,
) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := cli.Run(args, &stdout, &stderr)
	if code != wantCode {
		t.Errorf("exit code = %d want %d", code, wantCode)
	}
	combined := stdout.String() + stderr.String()
	if !strings.Contains(combined, wantOutput) {
		t.Errorf("output %q does not contain %q", combined, wantOutput)
	}
}

func TestRunCleanTree(t *testing.T) {
	dir := writeFixture(t, "vault.go", "package vault\n\ntype Vault struct{}\n")
	assertRun(t, []string{"go", dir}, 0, "")
}

func TestRunWithFindings(t *testing.T) {
	dir := writeFixture(t, "a.go", "package p\n\nvar x = 1\n")
	assertRun(t, []string{"go", dir}, 1, "a.go:3  rule 24")
}

func TestRunTreeFlags(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "internal", "engine", "other"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/m\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(root, "internal", "engine", "other", "a.go")
	if err := os.WriteFile(source, []byte("package other\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	assertRun(t, []string{"tree", root}, 1, "is not in the RFC tree")
	assertRun(t, []string{"tree", "--complete", root}, 1, "does not exist")
}

func TestRunRootWithoutModule(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"tree", "layers", "nogit"} {
		t.Run(name, func(t *testing.T) {
			assertRun(t, []string{name, root}, 2, "go.mod")
		})
	}
}

func TestRunUsageErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "no arguments", args: nil, want: "usage: rabbyte"},
		{name: "missing roots", args: []string{"go"}, want: "usage: rabbyte"},
		{name: "unknown check", args: []string{"rust", "."}, want: "unknown check"},
		{name: "missing root", args: []string{"go", "/definitely/not/here"}, want: "walk"},
		{name: "flags without roots", args: []string{"tree", "--complete"}, want: "usage: rabbyte"},
		{name: "unknown flag", args: []string{"tree", "--bogus", "."}, want: "bogus"},
		{name: "missing allowlist", args: []string{"nogit", "--allow", "/definitely/not/here", "."}, want: "allowlist"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertRun(t, test.args, 2, test.want)
		})
	}
}
