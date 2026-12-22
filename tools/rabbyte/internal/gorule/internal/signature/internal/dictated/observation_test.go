package dictated_test

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/signature/internal/dictated"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/source"
)

const (
	appModule = `module github.com/char2cs/crowbar/api

go 1.26

require github.com/charmbracelet/x/vt v0.1.0

replace github.com/charmbracelet/x/vt => ./third_party/x-vt
`
	libraryModule = "module github.com/charmbracelet/x/vt\n\ngo 1.26\n"
	library       = `package vt

type CursorStyle int

type Callbacks struct {
	AltScreen        func(bool)
	CursorVisibility func(visible bool)
	CursorStyle      func(style CursorStyle, blink bool)
	Data             any
}

type Generic[T any] struct {
	Set func(T, bool)
}

func Watch(func(bool)) {}
`
	header = "package model\n\nimport \"github.com/charmbracelet/x/vt\"\n\n"
	model  = header + `type vtModel struct{}

func (m *vtModel) callbacks() vt.Callbacks {
	return vt.Callbacks{AltScreen: m.observeAltScreen, CursorVisibility: m.observeCursorVisibility, CursorStyle: m.observeCursorStyle}
}

func (m *vtModel) observeAltScreen(on bool) {}

func (m *vtModel) observeCursorVisibility(visible bool) {}

func (m *vtModel) observeCursorStyle(style vt.CursorStyle, blink bool) {}
`
	screen   = "func screen(on bool) {}\n\n"
	control  = header + "func control(on bool) {}\n\nvar _ = vt.Callbacks{AltScreen: control}\n"
	exported = header + "type Model struct{}\n\nfunc (m *Model) Screen(on bool) {}\n\nfunc (m *Model) Callbacks() vt.Callbacks {\n\treturn vt.Callbacks{AltScreen: m.Screen}\n}\n"
	importer = "package app\n\nimport \"github.com/char2cs/crowbar/api/model\"\n\n"
)

func moduleTree(
	t *testing.T,
	files map[string]string,
) (root string) {
	t.Helper()
	root = t.TempDir()
	all := map[string]string{"go.mod": appModule, "third_party/x-vt/go.mod": libraryModule, "third_party/x-vt/vt.go": library}
	maps.Copy(all, files)
	for name, src := range all {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func assertExcused(
	t *testing.T,
	files map[string]string,
	want []string,
) {
	t.Helper()
	root := moduleTree(t, files)
	packages, err := source.Load([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for position, isExcused := range dictated.Params(packages) {
		relative, err := filepath.Rel(root, position.Filename)
		if err != nil {
			t.Fatal(err)
		}
		if isExcused {
			got = append(got, filepath.ToSlash(relative)+":"+strconv.Itoa(position.Line))
		}
	}
	slices.Sort(got)
	if !slices.Equal(slices.Compact(got), want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func one(src string) map[string]string {
	return map[string]string{"model/model.go": src, "model/control.go": control}
}

func TestParamsOwnership(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{name: "callbacks of an outside struct", files: one(model), want: []string{"model/control.go:5", "model/model.go:11", "model/model.go:13", "model/model.go:15"}},
		{name: "unkeyed outside literal", files: one(header + screen + "var _ = vt.Callbacks{screen, nil, nil, nil}\n"), want: []string{"model/control.go:5", "model/model.go:5"}},
		{name: "assigned to an outside field", files: one(header + screen + "func set(c *vt.Callbacks) {\n\tc.AltScreen = screen\n}\n"), want: []string{"model/control.go:5", "model/model.go:5"}},
		{name: "field of our own struct", files: one("package model\n\ntype callbacks struct{ screen func(bool) }\n\n" + screen + "var _ = callbacks{screen: screen}\n"), want: []string{"model/control.go:5"}},
		{name: "our type defined from the outside struct", files: one(header + "type ours vt.Callbacks\n\n" + screen + "var _ = ours{AltScreen: screen}\n"), want: []string{"model/control.go:5"}},
		{name: "field typed any", files: one(header + screen + "var _ = vt.Callbacks{Data: screen}\n"), want: []string{"model/control.go:5"}},
		{name: "generic outside struct", files: one(header + "func set(a int, on bool) {}\n\nvar _ = vt.Generic[int]{Set: set}\n"), want: []string{"model/control.go:5"}},
		{name: "bool where the outside type has none", files: one(header + "func style(first bool, blink bool) {}\n\nvar _ = vt.Callbacks{CursorStyle: style}\n")},
		{name: "converted before it is assigned", files: one(header + screen + "type handler func(bool)\n\nvar _ = vt.Callbacks{AltScreen: handler(screen)}\n"), want: []string{"model/control.go:5"}},
		{name: "argument of an outside function", files: one(header + screen + "var _ = []func(){func() { vt.Watch(screen) }}\n"), want: []string{"model/control.go:5"}},
		{name: "package that does not type-check", files: one(header + screen + "var _ = vt.Callbacks{AltScreen: screen}\n\nvar _ int = \"\"\n")},
		{
			name:  "package with a file the build ignores",
			files: map[string]string{"model/model.go": header + screen + "var _ = vt.Callbacks{AltScreen: screen}\n", "model/other.go": "//go:build ignore\n\npackage model\n\nfunc f() { screen(true) }\n"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertExcused(t, test.files, test.want)
		})
	}
}
