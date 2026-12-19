package render

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/fixture"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/generate"
)

const (
	PackageName = "bindings"
	ImportPath  = "example.com/bindings"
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

func Generate(
	t *testing.T,
	wit string,
) (output map[string]string) {
	t.Helper()
	contract := fixture.Load(t, map[string]string{"pkg/a.wit": fixture.Head + wit})
	files, err := generate.Generate(contract, generate.Options{Package: PackageName, Import: ImportPath, World: fixture.TestWorld})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	output = make(map[string]string, len(files))
	for _, file := range files {
		output[file.Name] = string(file.Content)
	}
	return output
}

func RequireFragments(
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
