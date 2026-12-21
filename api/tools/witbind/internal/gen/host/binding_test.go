package host_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/spec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"
)

func TestEmitImported(t *testing.T) {
	cases := []fragmentCase{
		{Name: "implementation interface", File: "i/iface_witbind.go", Wants: []string{"type Host interface {", "Open(ctx context.Context, name string)"}},
		{Name: "binding constructor", File: "i/iface_witbind.go", Wants: []string{"func NewBinding(", "builder.Build(ctx)"}},
		{Name: "instantiate with state", File: "i/iface_witbind.go", Wants: []string{"host.WithUserState(state)", "missing implementation"}},
		{Name: "resource type lookup", File: "i/iface_witbind.go", Wants: []string{"ExportedType(\"conn\").(*wacogo.TypeResource)"}},
		{Name: "method registration", File: "i/iface_witbind.go", Wants: []string{"\"[method]conn.send\"", "rtIConn.Borrow()"}},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Check)
	}
}

const (
	fixtureHead    = "package a:b@1.0.0;\n"
	fixtureWorld   = "a:b/w"
	genPackageName = "bindings"
	genImportPath  = "example.com/bindings"
)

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
		t.Fatalf("load: %v", err)
	}
	return loaded
}

func generateWit(
	t *testing.T,
	source string,
) (output map[string]string) {
	t.Helper()
	loaded := loadFixture(t, map[string]string{"pkg/a.wit": fixtureHead + source})
	files, err := gen.Generate(loaded, spec.Options{Package: genPackageName, Import: genImportPath, World: fixtureWorld})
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
	text := joinGenerated(output, name)
	if text == "" {
		t.Fatalf("file %s was not generated", name)
	}
	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Fatalf("%s lacks %q", name, want)
		}
	}
}

func joinGenerated(
	output map[string]string,
	name string,
) string {
	if text, found := output[name]; found {
		return text
	}
	prefix := strings.TrimSuffix(name, "_witbind.go") + "_"
	var joined strings.Builder
	for file, text := range output {
		if strings.HasPrefix(file, prefix) {
			joined.WriteString(text)
		}
	}
	return joined.String()
}

type fragmentCase struct {
	Name  string
	File  string
	Wants []string
}

func (tc fragmentCase) Check(t *testing.T) {
	requireFragments(t, generateWit(t, genKitchenWit), tc.File, tc.Wants)
}
