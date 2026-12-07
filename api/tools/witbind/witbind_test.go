package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	realWit      = "../../wit/crowbar-extension@1"
	goldenDir    = "testdata/golden"
	goldenPkg    = "bindings"
	goldenSuffix = ".golden"
	garbageWit   = "package a:b@1.0.0;\ninterface i {\n"
)

func readDir(
	t *testing.T,
	dir string,
) (
	files map[string]string,
) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir %s: %v", dir, err)
	}
	files = make(map[string]string, len(entries))
	for _, entry := range entries {
		data, readErr := os.ReadFile(filepath.Join(dir, entry.Name()))
		if readErr != nil {
			t.Fatalf("ReadFile %s: %v", entry.Name(), readErr)
		}
		files[entry.Name()] = string(data)
	}
	return files
}

func TestRunMatchesGoldenForRealWorld(t *testing.T) {
	out := filepath.Join(t.TempDir(), "nested", "out")
	args := []string{"-wit", realWit, "-out", out, "-pkg", goldenPkg}
	if err := run(args, &bytes.Buffer{}); err != nil {
		t.Fatalf("run: %v", err)
	}
	got, want := readDir(t, out), readDir(t, goldenDir)
	if len(got) != len(want) {
		t.Fatalf("generated %d files, golden has %d", len(got), len(want))
	}
	for name, content := range want {
		if got[strings.TrimSuffix(name, goldenSuffix)] != content {
			t.Fatalf("%s differs from golden", name)
		}
	}
}

func TestGoldenCarriesNoComments(t *testing.T) {
	for name, content := range readDir(t, goldenDir) {
		if hasCommentLine(content) {
			t.Fatalf("%s carries a comment", name)
		}
	}
}

func hasCommentLine(content string) bool {
	for _, line := range strings.Split(content, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "//") {
			return true
		}
	}
	return false
}

func TestRunRejects(t *testing.T) {
	broken := t.TempDir()
	if err := os.WriteFile(filepath.Join(broken, "a.wit"), []byte(garbageWit), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	tests := []rejectCase{
		{name: "no arguments", args: nil, want: "-wit is required"},
		{name: "missing out", args: []string{"-wit", realWit, "-pkg", goldenPkg}, want: "-out is required"},
		{name: "missing pkg", args: []string{"-wit", realWit, "-out", t.TempDir()}, want: "-pkg is required"},
		{name: "unknown flag", args: []string{"-nope"}, want: "parse arguments"},
		{name: "positional", args: []string{"-wit", realWit, "-out", "o", "-pkg", "p", "extra"}, want: "unexpected arguments"},
		{name: "missing wit dir", args: []string{"-wit", "absent", "-out", t.TempDir(), "-pkg", goldenPkg}, want: "load absent"},
		{name: "broken wit", args: []string{"-wit", broken, "-out", t.TempDir(), "-pkg", goldenPkg}, want: "load"},
		{name: "unknown world", args: []string{"-wit", realWit, "-out", t.TempDir(), "-pkg", goldenPkg, "-world", "x:y/z"}, want: "generate x:y/z"},
		{name: "out is a file", args: []string{"-wit", realWit, "-out", filepath.Join(blocker, "sub"), "-pkg", goldenPkg}, want: "create"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type rejectCase struct {
	name string
	args []string
	want string
}

func (tc rejectCase) check(t *testing.T) {
	err := run(tc.args, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), tc.want) {
		t.Fatalf("error = %v, want containing %q", err, tc.want)
	}
}

func TestRunFailsWhenTargetIsDirectory(t *testing.T) {
	out := t.TempDir()
	if err := os.Mkdir(filepath.Join(out, "abi.go"), 0o700); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	args := []string{"-wit", realWit, "-out", out, "-pkg", goldenPkg}
	err := run(args, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "write") {
		t.Fatalf("error = %v, want a write failure", err)
	}
}
