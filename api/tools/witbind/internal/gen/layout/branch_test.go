package layout_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/spec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"
)

func TestGenBranches(t *testing.T) {
	cases := []genFragmentCase{
		{name: "option arms", file: "codec_witbind.go", wants: []string{"func liftFlatOptIRec("}},
		{name: "result arms", file: "codec_witbind.go", wants: []string{"func storeMemResOwnIConnOrString("}},
		{name: "variant arms", file: "codec_witbind.go", wants: []string{"case 2:\n\t\tp, err := liftFlatIRec(a, in)"}},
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
	files, err := gen.Build(loaded, spec.Options{Package: genPackageName, World: genTestWorld})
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
