package generate_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/assemble"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/failure"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/fixture"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/generate"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/load"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/render"
)

const (
	genRealWorldID = "crowbar:extension/extension"
	genModulePath  = "github.com/char2cs/crowbar/api/tools/witbind/internal/generate"
)

func generateReal(
	t *testing.T,
	importPath string,
) []assemble.File {
	t.Helper()
	contract, err := load.Load(os.DirFS(filepath.Join("..", "..", "..", "..")), "wit/crowbar-extension@1")
	if err != nil {
		t.Fatalf("LoadWit: %v", err)
	}
	files, err := generate.Generate(contract, generate.Options{Package: render.PackageName, Import: importPath, World: genRealWorldID})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	return files
}

func writeFiles(
	t *testing.T,
	dir string,
	files []assemble.File,
) {
	t.Helper()
	for _, file := range files {
		target := filepath.Join(dir, file.Name)
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			t.Fatalf("mkdir %s: %v", file.Name, err)
		}
		if err := os.WriteFile(target, file.Content, 0o600); err != nil {
			t.Fatalf("write %s: %v", file.Name, err)
		}
	}
}

func TestGenerateBuildsRealWorld(t *testing.T) {
	dir, err := os.MkdirTemp(".", "gentmp")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	writeFiles(t, dir, generateReal(t, genModulePath+"/"+filepath.Base(dir)))
	command := exec.CommandContext(t.Context(), "go", "build", "./"+dir+"/...")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("go build: %v\n%s", err, output)
	}
}

func TestGenerateIsDeterministic(t *testing.T) {
	first, second := generateReal(t, render.ImportPath), generateReal(t, render.ImportPath)
	for index := range first {
		if first[index].Name != second[index].Name || string(first[index].Content) != string(second[index].Content) {
			t.Fatalf("file %s differs between runs", first[index].Name)
		}
	}
}

type generateRejectsCase struct {
	name    string
	wit     string
	options generate.Options
}

func (tc generateRejectsCase) check(t *testing.T) {
	contract := fixture.Load(t, map[string]string{"pkg/a.wit": fixture.Head + tc.wit})
	if _, err := generate.Generate(contract, tc.options); !errors.Is(err, failure.Err) {
		t.Fatalf("error = %v, want a generate error", err)
	}
}

func TestGenerateRejects(t *testing.T) {
	plain := "interface i { f: func(); }\nworld w { import i; }"
	cases := []generateRejectsCase{
		{name: "missing package", wit: plain, options: generate.Options{World: fixture.TestWorld}},
		{name: "unknown world", wit: plain, options: generate.Options{Package: "p", Import: render.ImportPath, World: "a:b/nope"}},
		{name: "exported resource", wit: "interface i { resource r { m: func(); } }\nworld w { export i; }", options: generate.Options{Package: "p", Import: render.ImportPath, World: fixture.TestWorld}},
		{name: "own handle lifted", wit: "interface i { resource r {} f: func(x: own<r>); }\nworld w { import i; }", options: generate.Options{Package: "p", Import: render.ImportPath, World: fixture.TestWorld}},
		{name: "borrow handle lowered", wit: "interface i { resource r {} f: func() -> borrow<r>; }\nworld w { import i; }", options: generate.Options{Package: "p", Import: render.ImportPath, World: fixture.TestWorld}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func TestGenerateFileNames(t *testing.T) {
	var names []string
	for _, file := range generateReal(t, render.ImportPath) {
		names = append(names, file.Name)
	}
	joined := strings.Join(names, " ")
	for _, want := range []string{"abi/abi_witbind.go", "abi/tuple_witbind.go", "world_witbind.go", "folders/iface_witbind.go", "folders/codec_witbind.go", "types/iface2_witbind.go", "types/lift/alias_witbind.go", "types/lift/codec_witbind.go", "types/lower/codec_witbind.go", "abi/primitive_witbind.go", "guest/iface_witbind.go", "types/iface_witbind.go"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("files = %s, missing %s", joined, want)
		}
	}
}
