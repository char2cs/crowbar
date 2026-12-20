package crossrule_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/crossrule"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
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
	t.Chdir(root)
	findings, err := crossrule.Run([]string{"."})
	if err != nil {
		t.Fatal(err)
	}
	got := finding.Strings(findings)
	want := []string{
		"api/api.go:4  rule 16  reaches ../app/pkg outside its top-level folder",
		"api/api.go:7  rule 16  imports example.com/gitext/guest from another top-level folder",
		"api/api.go:11  rule 16  reaches ../app/panes/fixture.json outside its top-level folder",
		"api/go.mod:5  rule 16  reaches ../extensions/git outside its top-level folder",
		"api/go.work:5  rule 16  reaches ../app outside its top-level folder",
		"app/crates/ui/Cargo.toml:6  rule 16  reaches ../../../api/crate outside its top-level folder",
		"app/crates/ui/src/lib.rs:1  rule 16  reaches ../../../../api/mod.rs outside its top-level folder",
		"app/crates/ui/src/lib.rs:13  rule 16  reaches ../../../../api/blob.bin outside its top-level folder",
		"app/crates/ui/src/lib.rs:14  rule 16  reaches ../../../../api/gen.rs outside its top-level folder",
		"app/crates/ui/src/lib.rs:17  rule 16  reaches ../../../../api/data.json outside its top-level folder",
		"app/panes/package.json:4  rule 16  reaches ../../api/pkg outside its top-level folder",
		"app/panes/package.json:5  rule 16  reaches ../../../api/pkg outside its top-level folder",
		"app/panes/src/a.tsx:1  rule 16  reaches ../../../api/x outside its top-level folder",
		"app/panes/tsconfig.json:5  rule 16  reaches ../../api/web/* outside its top-level folder",
		"app/panes/tsconfig.json:8  rule 16  reaches ../../extensions/git/ui outside its top-level folder",
		"extensions/git/ui/index.ts:1  rule 16  reaches ../../../app/panes/src/sdk outside its top-level folder",
		"extensions/git/ui/index.ts:4  rule 16  reaches ../../../api/x outside its top-level folder",
		"extensions/git/ui/index.ts:6  rule 16  reaches ../../../api/data.json outside its top-level folder",
		"extensions/git/ui/index.ts:8  rule 16  reaches ../../../app/x outside its top-level folder",
		"extensions/git/ui/index.ts:9  rule 16  reaches ../../../api/y outside its top-level folder",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestRunSyntaxes(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			name:  "javascript sources",
			files: map[string]string{"app/a.js": "import x from \"../../api/x\";\n", "app/b.mjs": "const y = require(\"../../api/y\");\n", "app/c.cjs": "const z = require(\"../../api/z\");\n", "app/d.jsx": "import w from \"../../api/w\";\n"},
			want: []string{
				"app/a.js:1  rule 16  reaches ../../api/x outside its top-level folder",
				"app/b.mjs:1  rule 16  reaches ../../api/y outside its top-level folder",
				"app/c.cjs:1  rule 16  reaches ../../api/z outside its top-level folder",
				"app/d.jsx:1  rule 16  reaches ../../api/w outside its top-level folder",
			},
		},
		{
			name:  "url resolved against the module",
			files: map[string]string{"app/a.ts": "const u = new URL(\"../../api/u\", import.meta.url);\n"},
			want:  []string{"app/a.ts:1  rule 16  reaches ../../api/u outside its top-level folder"},
		},
		{
			name:  "url split over lines",
			files: map[string]string{"app/a.ts": "const u = new URL(\n  \"../../api/u\",\n  import.meta.url,\n);\nconst v = [\n  \"../../api/v\",\n];\n"},
			want:  []string{"app/a.ts:2  rule 16  reaches ../../api/u outside its top-level folder"},
		},
		{
			name:  "url inside the folder",
			files: map[string]string{"app/a.ts": "const u = new URL(\"./a.json\", import.meta.url);\n"},
		},
		{
			name:  "cargo workspace members",
			files: map[string]string{"app/Cargo.toml": "[workspace]\nmembers = [\n  \"crates/ui\",\n  \"../../api/crate\",\n]\n", "app/crates/ui/Cargo.toml": "[package]\nname = \"ui\"\n"},
			want:  []string{"app/Cargo.toml:4  rule 16  reaches ../../api/crate outside its top-level folder"},
		},
		{
			name: "manifest dir concatenation",
			files: map[string]string{
				"app/crates/ui/Cargo.toml": "[package]\nname = \"ui\"\n",
				"app/crates/ui/src/lib.rs": "const A: &[u8] = include_bytes!(concat!(env!(\"CARGO_MANIFEST_DIR\"), \"/../../../api/blob\"));\nconst B: &[u8] = include_bytes!(concat!(env!(\"CARGO_MANIFEST_DIR\"), \"/../shared/blob\"));\nconst C: &str = include_str!(concat!(env!(\"CARGO_MANIFEST_DIR\"), \"/data.json\"));\n",
			},
			want: []string{"app/crates/ui/src/lib.rs:1  rule 16  reaches ../../../api/blob outside its top-level folder"},
		},
		{
			name: "manifest dir join",
			files: map[string]string{
				"app/Cargo.toml": "[package]\nname = \"ui\"\n",
				"app/src/lib.rs": "fn f() { let _ = Path::new(env!(\"CARGO_MANIFEST_DIR\")).join(\"../api/x\"); }\n",
			},
			want: []string{"app/src/lib.rs:1  rule 16  reaches ../api/x outside its top-level folder"},
		},
		{
			name:  "workspace and portal specs",
			files: map[string]string{"app/package.json": "{\n  \"dependencies\": {\n    \"a\": \"workspace:../../api/a\",\n    \"b\": \"portal:../../api/b\",\n    \"c\": \"workspace:*\",\n    \"d\": \"portal:./local\"\n  }\n}\n"},
			want: []string{
				"app/package.json:3  rule 16  reaches ../../api/a outside its top-level folder",
				"app/package.json:4  rule 16  reaches ../../api/b outside its top-level folder",
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertSyntaxFindings(t, test.files, test.want)
		})
	}
}

func assertSyntaxFindings(
	t *testing.T,
	files map[string]string,
	want []string,
) {
	t.Helper()
	root := writeTree(t, files)
	t.Chdir(root)
	findings, err := crossrule.Run([]string{"."})
	if err != nil {
		t.Fatal(err)
	}
	if got := finding.Strings(findings); !slices.Equal(got, want) {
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

func TestRunCleanTree(t *testing.T) {
	root := writeTree(t, map[string]string{
		"api/go.mod":                "module example.com/api\n\ngo 1.26\n\nreplace example.com/inner => ./inner\n",
		"api/go.work":               "go 1.26\n\nuse ./\n",
		"api/a.go":                  "package a\n\nimport \"example.com/api/inner\"\n\nconst data = \"./testdata/x.json\"\nconst trap = \"../../../etc/passwd\"\n",
		"app/Cargo.toml":            "[dependencies]\nshared = { path = \"crates/shared\" }\n",
		"app/src/lib.rs":            "const A: &str = include_str!(\"a.txt\");\nfn f() { let _ = std::fs::read_to_string(\"data/a.json\"); }\n",
		"app/panes/package.json":    "{\"dependencies\": {\"x\": \"file:./lib\"}}\n",
		"app/panes/tsconfig.json":   "{\"compilerOptions\": {\"paths\": {\"@/*\": [\"./src/*\"]}}}\n",
		"app/panes/src/a.ts":        "import { b } from \"./b\";\nconst c = readFileSync(join(__dirname, \"../fixtures/a.json\"));\n",
		"extensions/git/go.mod":     "module example.com/gitext\n\ngo 1.26\n",
		"extensions/git/Makefile":   "bundle:\n\tcp -r ../../app/panes/dist build/web\n",
		"extensions/git/ui/main.ts": "import x from \"react\";\n",
	})
	t.Chdir(root)
	findings, err := crossrule.Run([]string{"."})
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
