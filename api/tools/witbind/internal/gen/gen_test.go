package gen

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/spec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"
)

const (
	genRealWorldID = "crowbar:extension/extension"
)

func generateReal(t *testing.T) []spec.File {
	t.Helper()
	loaded, err := wit.Load(os.DirFS(filepath.Join("..", "..", "..", "..")), "wit/crowbar-extension@1")
	if err != nil {
		t.Fatalf("LoadWit: %v", err)
	}
	files, err := Build(loaded, spec.Options{Package: genPackageName, World: genRealWorldID})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	return files
}

func writeFiles(
	t *testing.T,
	dir string,
	files []spec.File,
) {
	t.Helper()
	for _, file := range files {
		if err := os.WriteFile(filepath.Join(dir, file.Name), file.Content, 0o600); err != nil {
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
	writeFiles(t, dir, generateReal(t))
	command := exec.CommandContext(t.Context(), "go", "build", "./"+dir)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("go build: %v\n%s", err, output)
	}
}

func TestGenerateIsDeterministic(t *testing.T) {
	first, second := generateReal(t), generateReal(t)
	for index := range first {
		if first[index].Name != second[index].Name || string(first[index].Content) != string(second[index].Content) {
			t.Fatalf("file %s differs between runs", first[index].Name)
		}
	}
}

type generateRejectsCase struct {
	name    string
	wit     string
	options spec.Options
}

func (tc generateRejectsCase) check(t *testing.T) {
	loaded := loadFixture(t, map[string]string{"pkg/a.wit": genFixtureHead + tc.wit})
	if _, err := Build(loaded, tc.options); !errors.Is(err, spec.ErrGen) {
		t.Fatalf("error = %v, want a generate error", err)
	}
}

func TestGenerateRejects(t *testing.T) {
	plain := "interface i { f: func(); }\nworld w { import i; }"
	cases := []generateRejectsCase{
		{name: "missing package", wit: plain, options: spec.Options{World: genTestWorld}},
		{name: "unknown world", wit: plain, options: spec.Options{Package: "p", World: "a:b/nope"}},
		{name: "exported resource", wit: "interface i { resource r { m: func(); } }\nworld w { export i; }", options: spec.Options{Package: "p", World: genTestWorld}},
		{name: "own handle lifted", wit: "interface i { resource r {} f: func(x: own<r>); }\nworld w { import i; }", options: spec.Options{Package: "p", World: genTestWorld}},
		{name: "borrow handle lowered", wit: "interface i { resource r {} f: func() -> borrow<r>; }\nworld w { import i; }", options: spec.Options{Package: "p", World: genTestWorld}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

const (
	genTestWorld   = "a:b/w"
	genFixtureHead = "package a:b@1.0.0;\n"
	genPackageName = "bindings"
)

func fixtureFS(files map[string]string) (fsys fstest.MapFS) {
	fsys = fstest.MapFS{}
	for name, content := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(content)}
	}
	return fsys
}

func loadFixture(
	t *testing.T,
	files map[string]string,
) *contract.Contract {
	t.Helper()
	loaded, err := wit.Load(fixtureFS(files), "pkg")
	if err != nil {
		t.Fatalf("LoadWit: %v", err)
	}
	return loaded
}

func generateWit(
	t *testing.T,
	witDir string,
) (output map[string]string) {
	t.Helper()
	loaded := loadFixture(t, map[string]string{"pkg/a.wit": genFixtureHead + witDir})
	files, err := Build(loaded, spec.Options{Package: genPackageName, World: genTestWorld})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	output = make(map[string]string, len(files))
	for _, file := range files {
		output[file.Name] = string(file.Content)
	}
	return output
}

func requireFragments(
	t *testing.T,
	output map[string]string,
	name string,
	wants []string,
) {
	t.Helper()
	source, found := output[name]
	if !found {
		t.Fatalf("file %s was not generated", name)
	}
	for _, want := range wants {
		if !strings.Contains(source, want) {
			t.Fatalf("%s lacks %q", name, want)
		}
	}
}

const genKitchenWit = `
interface i {
  record rec { a: u8, b: string }
  variant shape { dot, circle(u32), named(rec) }
  enum color { red, green }
  flags perm { read, write }
  resource conn { send: func(data: list<u8>) -> u32; }
  open: func(name: string) -> result<conn, string>;
  paint: func(c: color, p: perm, s: shape, o: option<rec>, t: tuple<u8, string>, l: list<rec>) -> result<_, string>;
}
world w { import i; }
`

type genFragmentCase struct {
	name  string
	file  string
	wants []string
}

func (tc genFragmentCase) check(t *testing.T) {
	requireFragments(t, generateWit(t, genKitchenWit), tc.file, tc.wants)
}
