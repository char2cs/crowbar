package crossrule_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/crossrule"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/findingtest"
)

func writeTree(
	t *testing.T,
	files map[string]string,
) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func assertRunFails(
	t *testing.T,
	files map[string]string,
) {
	t.Helper()
	if _, err := crossrule.Run([]string{writeTree(t, files)}); err == nil {
		t.Error("expected error")
	}
}

func TestRun(t *testing.T) {
	root := filepath.Join("testdata", "repo")
	findings, err := crossrule.Run([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	got := findingtest.Lines(findings, root)
	want := []string{
		"api/api.go:7  rule 16  imports example.com/gitext/guest from another top-level folder",
		"api/api.go:8  rule 16  reaches ../app/pkg outside its top-level folder",
		"api/go.mod:5  rule 16  reaches ../extensions/git outside its top-level folder",
		"app/crates/ui/Cargo.toml:6  rule 16  reaches ../../../api/crate outside its top-level folder",
		"app/crates/ui/src/lib.rs:1  rule 16  reaches ../../../../api/mod.rs outside its top-level folder",
		"app/crates/ui/src/lib.rs:13  rule 16  reaches ../../../../api/blob.bin outside its top-level folder",
		"app/crates/ui/src/lib.rs:14  rule 16  reaches ../../../../api/gen.rs outside its top-level folder",
		"app/panes/package.json:4  rule 16  reaches ../../api/pkg outside its top-level folder",
		"app/panes/package.json:5  rule 16  reaches ../../../api/pkg outside its top-level folder",
		"app/panes/src/a.tsx:1  rule 16  reaches ../../../api/x outside its top-level folder",
		"app/panes/tsconfig.json:5  rule 16  reaches ../../api/web/* outside its top-level folder",
		"app/panes/tsconfig.json:8  rule 16  reaches ../../extensions/git/ui outside its top-level folder",
		"extensions/git/ui/index.ts:1  rule 16  reaches ../../../app/panes/src/sdk outside its top-level folder",
		"extensions/git/ui/index.ts:4  rule 16  reaches ../../../api/x outside its top-level folder",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestRunWithoutFolders(t *testing.T) {
	findings, err := crossrule.Run([]string{t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 0 {
		t.Errorf("got %v want none", findings)
	}
}

func TestRunErrors(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
	}{
		{name: "module without declaration", files: map[string]string{"api/go.mod": "go 1.26\n"}},
		{name: "unparsable go file", files: map[string]string{"api/go.mod": "module a\n", "api/a.go": "package a\nimport (\n"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertRunFails(t, test.files)
		})
	}
}
