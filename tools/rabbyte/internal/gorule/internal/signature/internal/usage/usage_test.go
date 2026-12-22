package usage_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/signature/internal/usage"
)

const (
	appModule = "module example.com/app\n\ngo 1.26\n\nrequire example.com/lib v0.0.0\n\nreplace example.com/lib => ../lib\n"
	libModule = "module example.com/lib\n\ngo 1.26\n"
	library   = `package lib

type Callbacks struct {
	Screen func(bool)
	Cursor func(style int, blink bool)
}

type Toggle func(bool)

type Switch interface {
	Flip(on bool)
}

func Register(func(bool)) {}

func Each[T any](func(T, bool)) {}

func Keep(any) {}

type Handler[T any] func(T)

type Box[T any] struct{ Run T }
`
)

func tree(
	t *testing.T,
	app map[string]string,
) (root string) {
	t.Helper()
	root = t.TempDir()
	write(t, filepath.Join(root, "lib", "go.mod"), libModule)
	write(t, filepath.Join(root, "lib", "lib.go"), library)
	write(t, filepath.Join(root, "app", "go.mod"), appModule)
	for name, src := range app {
		write(t, filepath.Join(root, "app", name), src)
	}
	return root
}

func write(
	t *testing.T,
	path string,
	src string,
) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
}

type testCase struct {
	name string
	app  map[string]string
	want []string
}

func source(body string) map[string]string {
	return map[string]string{"a.go": "package app\n\nimport \"example.com/lib\"\n\nvar _ lib.Toggle\n\n" + body}
}

func dictated(
	t *testing.T,
	root string,
	names []string,
) (lines []string) {
	t.Helper()
	paths := make([]string, 0, len(names))
	for _, name := range names {
		paths = append(paths, filepath.Join(root, "app", name))
	}
	found, err := usage.Dictated(paths)
	if err != nil {
		t.Fatal(err)
	}
	for position := range found {
		lines = append(lines, describe(t, position))
	}
	slices.Sort(lines)
	return lines
}

func describe(
	t *testing.T,
	position usage.Position,
) string {
	t.Helper()
	src, err := os.ReadFile(filepath.Clean(position.Path))
	if err != nil {
		t.Fatal(err)
	}
	before := string(src[:position.Offset])
	line := before[strings.LastIndex(before, "\n")+1:]
	name := strings.TrimSpace(line)
	return filepath.Base(position.Path) + " " + name
}

func run(
	t *testing.T,
	cases []testCase,
) {
	t.Helper()
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			assertDictated(t, test)
		})
	}
}

func assertDictated(
	t *testing.T,
	test testCase,
) {
	t.Helper()
	names := make([]string, 0, len(test.app))
	for name := range test.app {
		names = append(names, name)
	}
	got := dictated(t, tree(t, test.app), names)
	if !slices.Equal(got, test.want) {
		t.Errorf("got %q want %q", got, test.want)
	}
}

const declaredOutside = "package app\n\nimport \"example.com/lib\"\n\nfunc screen(\n\ton bool,\n) {\n}\n\nvar _ lib.Toggle = screen\n"

func TestDictated(t *testing.T) {
	run(t, []testCase{
		{
			name: "three callbacks of an outside struct",
			app: source(`type m struct{}

func (m) screen(
	on bool,
) {
}

func (m) visible(
	seen bool,
) {
}

func (m) cursor(
	style int,
	blink bool,
) {
}

func (model m) build() []lib.Callbacks {
	return []lib.Callbacks{
		{Screen: model.screen, Cursor: model.cursor},
		{Screen: model.visible},
	}
}
`),
			want: []string{"a.go blink", "a.go on", "a.go seen"},
		},
		{
			name: "one direct call keeps the finding",
			app: source(`func screen(
	on bool,
) {
}

var _ = lib.Callbacks{Screen: screen}

func call() {
	screen(true)
}
`),
		},
		{
			name: "a call from a test keeps the finding",
			app: map[string]string{
				"a.go":      "package app\n\nimport \"example.com/lib\"\n\nfunc screen(\n\ton bool,\n) {\n}\n\nvar _ = lib.Callbacks{Screen: screen}\n",
				"a_test.go": "package app\n\nimport \"testing\"\n\nfunc TestScreen(t *testing.T) {\n\tscreen(true)\n}\n",
			},
		},
		{
			name: "an unused function keeps the finding",
			app: source(`func screen(
	on bool,
) {
}
`),
		},
		{
			name: "a package that does not type check grants nothing",
			app: source(`func screen(
	on bool,
) {
}

var _ = lib.Callbacks{Screen: screen}

var _ int = "no"
`),
		},
		{
			name: "an unrelated broken package changes nothing",
			app: map[string]string{
				"a.go":   declaredOutside,
				"b/b.go": "package b\n\nvar _ int = \"no\"\n",
			},
			want: []string{"a.go on"},
		},
		{
			name: "a broken package that calls an exported function",
			app: map[string]string{
				"a.go":   "package app\n\nimport \"example.com/lib\"\n\nfunc Screen(\n\ton bool,\n) {\n}\n\nvar _ lib.Toggle = Screen\n",
				"b/b.go": "package b\n\nimport \"example.com/app\"\n\nvar _ int = \"no\"\n\nfunc f() {\n\tapp.Screen(true)\n}\n",
			},
		},
	})
}

func TestDictatedOutsideAnyModule(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.go")
	write(t, path, "package a\n\nfunc screen(on bool) {}\n")
	found, err := usage.Dictated([]string{path})
	if err != nil || len(found) != 0 {
		t.Errorf("found %v err %v", found, err)
	}
}
