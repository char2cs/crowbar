package usage_test

import "testing"

func TestDictatedWithUncheckedFiles(t *testing.T) {
	declared := "package app\n\nimport \"example.com/lib\"\n\nfunc screen(\n\ton bool,\n) {\n}\n\nvar _ = lib.Callbacks{Screen: screen}\n"
	exported := "package app\n\nimport \"example.com/lib\"\n\nfunc Screen(\n\ton bool,\n) {\n}\n\nvar _ = lib.Callbacks{Screen: Screen}\n"
	run(t, []testCase{
		{
			name: "a tagged file of the package calls it",
			app:  map[string]string{"a.go": declared, "b.go": "//go:build never\n\npackage app\n\nfunc f() {\n\tscreen(true)\n}\n"},
		},
		{
			name: "a tagged file of another package calls an exported one",
			app:  map[string]string{"a.go": exported, "b/b.go": "//go:build never\n\npackage b\n\nimport \"example.com/app\"\n\nfunc f() {\n\tapp.Screen(true)\n}\n"},
		},
		{
			name: "a tagged file of another package cannot reach an unexported one",
			app:  map[string]string{"a.go": declared, "b/b.go": "//go:build never\n\npackage b\n\nfunc screen(int) {}\n\nfunc f() {\n\tscreen(1)\n}\n"},
			want: []string{"a.go on"},
		},
		{
			name: "testdata and nested modules are not ours",
			app: map[string]string{
				"a.go":          exported,
				"testdata/b.go": "package b\n\nvar _ = Screen\n",
				"nested/go.mod": "module example.com/nested\n",
				"nested/b/b.go": "package b\n\nvar _ = Screen\n",
			},
			want: []string{"a.go on"},
		},
	})
}
