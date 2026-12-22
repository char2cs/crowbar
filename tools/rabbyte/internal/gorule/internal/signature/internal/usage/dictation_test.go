package usage_test

import "testing"

const flipper = `type r struct{}

func (r) Flip(
	on bool,
) {
}

`

func TestDictatedByType(t *testing.T) {
	run(t, []testCase{
		{name: "outside interface implementation", app: source(flipper + "var _ lib.Switch = r{}\n"), want: []string{"a.go on"}},
		{name: "embedded outside interface", app: source(flipper + "type mine interface{ lib.Switch }\n\nvar _ mine = r{}\n"), want: []string{"a.go on"}},
		{name: "interface declared by us", app: source(flipper + "type mine interface{ Flip(on bool) }\n\nvar _ mine = r{}\n")},
		{name: "implementation never used as the interface", app: source(flipper)},
		{name: "implementation also called directly", app: source(flipper + "var _ lib.Switch = r{}\n\nfunc f() {\n\tr{}.Flip(true)\n}\n")},
		{name: "our own func type", app: source(screen + "type mine func(bool)\n\nvar _ mine = screen\n")},
		{name: "our own field", app: source(screen + "var _ = struct{ run func(bool) }{run: screen}\n")},
		{name: "our own type on the way to theirs", app: source(screen + "type mine func(bool)\n\nvar _ = lib.Toggle(mine(screen))\n")},
		{name: "also used as our own type", app: source(screen + "var _ lib.Toggle = screen\n\nvar _ func(bool) = screen\n")},
		{
			name: "a position the outside type leaves open",
			app: source(`func both(
	first bool,
	second bool,
) {
}

func f() {
	lib.Each(both)
}
`),
			want: []string{"a.go second"},
		},
		{name: "their generic type given our bool", app: source(screen + "var _ lib.Handler[bool] = screen\n")},
		{name: "their generic struct given our func type", app: source(screen + "var _ = lib.Box[func(bool)]{Run: screen}\n")},
		{name: "converted and called at once", app: source(screen + "func f() {\n\t(lib.Toggle(screen))(true)\n}\n")},
		{name: "their struct given their func type", app: source(screen + "var _ = lib.Box[lib.Toggle]{Run: screen}\n"), want: []string{"a.go on"}},
		{name: "promoted method", app: source(flipper + "type outer struct{ r }\n\nvar _ lib.Switch = outer{}\n"), want: []string{"a.go on"}},
		{name: "promoted method called directly", app: source(flipper + "type outer struct{ r }\n\nvar _ lib.Switch = outer{}\n\nfunc f() {\n\touter{}.Flip(true)\n}\n")},
		{
			name: "exported and called from another package",
			app: map[string]string{
				"a.go":   "package app\n\nimport \"example.com/lib\"\n\nfunc Screen(\n\ton bool,\n) {\n}\n\nvar _ lib.Toggle = Screen\n",
				"b/b.go": "package b\n\nimport \"example.com/app\"\n\nfunc f() {\n\tapp.Screen(true)\n}\n",
			},
		},
		{name: "method expression", app: source(flipper + "func f() {\n\tlib.Keep(r.Flip)\n\t_ = lib.Switch(r{})\n}\n")},
	})
}
