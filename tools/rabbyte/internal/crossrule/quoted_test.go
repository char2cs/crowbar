package crossrule_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/crossrule"
)

func assertAfter(
	t *testing.T,
	line string,
	keys []string,
	want []string,
) {
	t.Helper()
	got := crossrule.QuotedContinued("", line, keys...)
	if !slices.Equal(got, want) {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestAfter(t *testing.T) {
	tsKeys := []string{"from", "import", "import(", "require("}
	pathKeys := []string{"path="}
	tests := []struct {
		name string
		line string
		keys []string
		want []string
	}{
		{name: "named import", line: `import { a } from "../x/y"`, keys: tsKeys, want: []string{"../x/y"}},
		{name: "side effect import", line: `import '../x'`, keys: tsKeys, want: []string{"../x"}},
		{name: "dynamic import", line: "const m = await import(`../x`)", keys: tsKeys, want: []string{"../x"}},
		{name: "require", line: `const m = require("../x")`, keys: tsKeys, want: []string{"../x"}},
		{name: "export from", line: `export * from '../x'`, keys: tsKeys, want: []string{"../x"}},
		{name: "plain string is not an import", line: `const name = "../x"`, keys: tsKeys},
		{name: "word ending in a key", line: `const reimport = "../x"; xfrom "../y"`, keys: tsKeys},
		{name: "cargo inline table", line: `x = { path = "../crate", version = "1" }`, keys: pathKeys, want: []string{"../crate"}},
		{name: "cargo without spaces", line: `x = {path="../crate"}`, keys: pathKeys, want: []string{"../crate"}},
		{name: "rust path attribute", line: `#[path = "../mod.rs"]`, keys: pathKeys, want: []string{"../mod.rs"}},
		{name: "rust assignment is not an attribute", line: `let path = "../mod.rs";`, keys: []string{"#[path="}},
		{name: "rust attribute with attribute key", line: `#[path = "../mod.rs"]`, keys: []string{"#[path="}, want: []string{"../mod.rs"}},
		{name: "key inside a longer name", line: `x = { subpath = "../crate" }`, keys: pathKeys},
		{name: "two literals", line: `import a from "./a"; import b from "./b"`, keys: tsKeys, want: []string{"./a", "./b"}},
		{name: "escaped quote", line: `import a from "./a\"b"`, keys: tsKeys, want: []string{`./a\"b`}},
		{name: "unterminated literal", line: `import a from "./a`, keys: tsKeys},
		{name: "empty line", line: "", keys: tsKeys},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertAfter(t, test.line, test.keys, test.want)
		})
	}
}

func assertAll(
	t *testing.T,
	line string,
	want []string,
) {
	t.Helper()
	if got := crossrule.QuotedAll(line); !slices.Equal(got, want) {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestAll(t *testing.T) {
	tests := []struct {
		name string
		line string
		want []string
	}{
		{name: "json value", line: `"left": "file:../x",`, want: []string{"left", "file:../x"}},
		{name: "array", line: `"@a/*": ["../a/*", './b/*']`, want: []string{"@a/*", "../a/*", "./b/*"}},
		{name: "unterminated", line: `"a": "b`, want: []string{"a"}},
		{name: "none", line: `{}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertAll(t, test.line, test.want)
		})
	}
}

func TestContinued(t *testing.T) {
	keys := []string{"new URL(", "path="}
	tests := []struct {
		name string
		lead string
		line string
		want []string
	}{
		{name: "literal opening the next line", lead: "const u = new URL(", line: `  "../x",`, want: []string{"../x"}},
		{name: "lead without a key", lead: "const u = f(", line: `  "../x",`},
		{name: "literal after code ignores the lead", lead: "const u = new URL(", line: `  g("../x")`},
		{name: "no lead", line: `  "../x",`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertContinued(t, test.lead, test.line, keys, test.want)
		})
	}
}

func assertContinued(
	t *testing.T,
	lead string,
	line string,
	keys []string,
	want []string,
) {
	t.Helper()
	got := crossrule.QuotedContinued(lead, line, keys...)
	if !slices.Equal(got, want) {
		t.Errorf("got %q want %q", got, want)
	}
}
