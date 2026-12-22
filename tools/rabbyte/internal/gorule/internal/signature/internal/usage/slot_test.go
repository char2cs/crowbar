package usage_test

import "testing"

const screen = `func screen(
	on bool,
) {
}

`

func TestDictatedByEveryOutsideSlot(t *testing.T) {
	dictatedSlot := []string{"a.go on"}
	run(t, []testCase{
		{name: "argument", app: source(screen + "func f() {\n\tlib.Register(screen)\n}\n"), want: dictatedSlot},
		{name: "variadic argument", app: source(screen + "var _ = append([]lib.Toggle{}, screen)\n"), want: dictatedSlot},
		{name: "field assignment", app: source(screen + "func f(c *lib.Callbacks) {\n\tc.Screen = screen\n}\n"), want: dictatedSlot},
		{name: "typed var", app: source(screen + "var _ lib.Toggle = screen\n"), want: dictatedSlot},
		{name: "conversion", app: source(screen + "var _ = lib.Toggle(screen)\n"), want: dictatedSlot},
		{name: "result", app: source(screen + "func f() lib.Toggle {\n\treturn screen\n}\n"), want: dictatedSlot},
		{name: "slice element", app: source(screen + "var _ = []lib.Toggle{screen}\n"), want: dictatedSlot},
		{name: "map value", app: source(screen + "var _ = map[int]lib.Toggle{1: screen}\n"), want: dictatedSlot},
		{name: "channel send", app: source(screen + "func f(c chan lib.Toggle) {\n\tc <- screen\n}\n"), want: dictatedSlot},
		{name: "unkeyed field", app: source(screen + "var _ = lib.Callbacks{screen, nil}\n"), want: dictatedSlot},
		{name: "outside any", app: source(screen + "func f() {\n\tlib.Keep(screen)\n}\n")},
	})
}
