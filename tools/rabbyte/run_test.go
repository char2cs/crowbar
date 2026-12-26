package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	code := run(args, &stdout, &stderr)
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
	for _, name := range []string{"tree", "layers"} {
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

func TestRunPlan(t *testing.T) {
	tests := []struct {
		name     string
		plan     string
		wantCode int
		want     string
	}{
		{
			name:     "clean plan",
			plan:     `{"folders":{"api/internal/core/a":["a.go","b.go"]},"imports":{"api/internal/adapter/x":["api/internal/domain/y"]}}`,
			wantCode: 0,
		},
		{
			name:     "crowded folder",
			plan:     `{"folders":{"api/internal/core/a":["a.go","b.go","c.go","d.go","e.go","f.go","g.go","h.go"]}}`,
			wantCode: 1,
			want:     "holds 8 source files",
		},
		{
			name:     "layer violation",
			plan:     `{"imports":{"api/internal/core/a":["api/internal/adapter/x"]}}`,
			wantCode: 1,
			want:     "rule 17",
		},
		{
			name:     "cycle",
			plan:     `{"imports":{"x":["y"],"y":["x"]}}`,
			wantCode: 1,
			want:     "import cycle x -> y -> x",
		},
		{
			name:     "malformed plan",
			plan:     `{`,
			wantCode: 2,
			want:     "plan",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir := writeFixture(t, "plan.json", test.plan)
			assertRun(t, []string{"plan", filepath.Join(dir, "plan.json")}, test.wantCode, test.want)
		})
	}
}

func TestRunNewChecks(t *testing.T) {
	tests := []struct {
		name  string
		check string
		file  string
		src   string
		want  string
	}{
		{name: "import shadowing", check: "go", file: "a.go", src: "package p\n\nimport \"strings\"\n\nvar _ = strings.ToLower\n\nfunc f(strings int) {}\n", want: "rule 29"},
		{name: "oversized interface", check: "go", file: "a.go", src: "package p\n\ntype A interface {\n\tA()\n\tB()\n\tC()\n\tD()\n\tE()\n\tF()\n\tG()\n\tH()\n\tI()\n\tJ()\n\tK()\n\tL()\n\tM()\n}\n", want: "rule 28"},
		{name: "weak contrast", check: "contrast", file: "theme.css", src: ":root {\n  --background: #ffffff;\n  --syntax-keyword: #eeeeee;\n}\n.dark {\n  --background: #000000;\n}\n", want: "contrast 1.16"},
		{name: "single file folder", check: "folders", file: "a.go", src: "package p\n", want: "single source file"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir := writeFixture(t, test.file, test.src)
			assertRun(t, []string{test.check, dir}, 1, test.want)
		})
	}
}

func TestRunPlanWithBucketFolder(t *testing.T) {
	dir := writeFixture(t, "plan.json", `{"folders":{"api/internal/role":["a.go","b.go"]}}`)
	assertRun(t, []string{"plan", filepath.Join(dir, "plan.json")}, 1, "folder name is a bucket")
}
