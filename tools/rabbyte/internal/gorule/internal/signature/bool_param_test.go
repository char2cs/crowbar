package signature_test

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/rule"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/signature"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

func boolParams(t *testing.T) rule.PackageRule {
	t.Helper()
	return func(pkg *source.Package) []finding.Finding {
		findings, err := signature.BoolParams([]*source.Package{pkg})
		if err != nil {
			t.Fatal(err)
		}
		return findings
	}
}

func TestBoolParam(t *testing.T) {
	t.Chdir(t.TempDir())
	ruletest.RunPackageCases(t, boolParams(t), []ruletest.Case{
		ruletest.Body("bool param", "func f(a bool) {}\n", ruletest.At(1)),
		ruletest.Body("grouped bool params", "func f(a, b bool) {}\n", ruletest.At(1), ruletest.At(1)),
		ruletest.Body("bool result is fine", "func f() bool { return true }\n"),
		ruletest.Body("func literal", "var _ = func(on bool) {}\n", ruletest.At(1)),
		ruletest.Body("variadic bool", "func f(a ...bool) {}\n", ruletest.At(1)),
		ruletest.Body("bool slice", "func f(a []bool) {}\n", ruletest.At(1)),
		ruletest.Body("bool array", "func f(a [2]bool) {}\n", ruletest.At(1)),
		ruletest.Body("bool map value", "func f(a map[string]bool) {}\n", ruletest.At(1)),
		ruletest.Body("bool map key", "func f(a map[bool]string) {}\n", ruletest.At(1)),
		ruletest.Body("func taking bool", "func f(a func(bool)) {}\n", ruletest.At(1)),
		ruletest.Body("func returning bool", "func f(a func() bool) {}\n"),
		ruletest.Body("pointer to bool", "func f(a *bool) {}\n", ruletest.At(1)),
		ruletest.Body("channel of bool", "func f(a chan bool) {}\n", ruletest.At(1)),
		ruletest.Body("receive channel of bool", "func f(a <-chan bool) {}\n", ruletest.At(1)),
		ruletest.Body("interface method param", "type A interface {\n\tRun(on bool)\n}\n", ruletest.At(2)),
		ruletest.Body("interface method result is fine", "type A interface {\n\tOn() bool\n}\n"),
		ruletest.Body("non bool params", "func f(a int, b string) {}\n"),
	})
}

const terminalLibrary = `package vt

type Callbacks struct {
	AltScreen        func(bool)
	CursorVisibility func(visible bool)
	CursorStyle      func(style int, blink bool)
}

type Toggle interface {
	Toggle(on bool)
}

func Watch[T any](func(T, bool)) {}
`

const model = `package app

import "example.com/vt"

type model struct{}

func (m *model) callbacks() vt.Callbacks {
	return vt.Callbacks{
		AltScreen:        m.screen,
		CursorVisibility: m.visibility,
		CursorStyle:      m.style,
	}
}

func (m *model) screen(on bool) {}

func (m *model) visibility(visible bool) {}

func (m *model) style(style int, blink bool) {}
`

func outsideTree(
	t *testing.T,
	app string,
) (root string) {
	t.Helper()
	root = t.TempDir()
	files := map[string]string{
		"vt/go.mod":  "module example.com/vt\n\ngo 1.26\n",
		"vt/vt.go":   terminalLibrary,
		"app/go.mod": "module example.com/app\n\ngo 1.26\n\nrequire example.com/vt v0.0.0\n\nreplace example.com/vt => ../vt\n",
		"app/a.go":   app,
	}
	for name, src := range files {
		writeFile(t, filepath.Join(root, name), src)
	}
	return filepath.Join(root, "app")
}

func writeFile(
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

func assertOutsideLines(
	t *testing.T,
	app string,
	want []string,
) {
	t.Helper()
	packages, err := source.Load([]string{outsideTree(t, app)})
	if err != nil {
		t.Fatal(err)
	}
	findings, err := signature.BoolParams(packages)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, found := range findings {
		got = append(got, strconv.Itoa(found.Line))
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestBoolParamDictatedOutside(t *testing.T) {
	const header = "package app\n\nimport \"example.com/vt\"\n\n"
	tests := []struct {
		name string
		app  string
		want []string
	}{
		{name: "callbacks of an outside struct", app: model},
		{
			name: "the same method also called directly",
			app:  model + "\nfunc (m *model) reset() {\n\tm.screen(false)\n}\n",
			want: []string{"15"},
		},
		{
			name: "a func value for our own type",
			app:  header + "var _ vt.Callbacks\n\ntype handler func(bool)\n\nfunc screen(on bool) {}\n\nvar _ handler = screen\n",
			want: []string{"9"},
		},
		{
			name: "a bool where the outside type has none",
			app:  header + "func screen(first bool, second bool) {}\n\nfunc f() {\n\tvt.Watch(screen)\n}\n",
			want: []string{"5"},
		},
		{
			name: "an outside interface implementation",
			app:  header + "type lamp struct{}\n\nfunc (lamp) Toggle(on bool) {}\n\nvar _ vt.Toggle = lamp{}\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertOutsideLines(t, test.app, test.want)
		})
	}
}
