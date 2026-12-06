package witbind

import "testing"

type genNamingCase struct {
	name     string
	input    string
	exported string
	local    string
	snake    string
}

func (tc genNamingCase) check(t *testing.T) {
	if got := genExported(tc.input); got != tc.exported {
		t.Fatalf("genExported = %q, want %q", got, tc.exported)
	}
	if got := genLocal(tc.input); got != tc.local {
		t.Fatalf("genLocal = %q, want %q", got, tc.local)
	}
	if got := genSnake(tc.input); got != tc.snake {
		t.Fatalf("genSnake = %q, want %q", got, tc.snake)
	}
}

func TestGenNaming(t *testing.T) {
	cases := []genNamingCase{
		{name: "single word", input: "folders", exported: "Folders", local: "folders", snake: "folders"},
		{name: "kebab", input: "needs-approval", exported: "NeedsApproval", local: "needsApproval", snake: "needs_approval"},
		{name: "digits", input: "s32-value", exported: "S32Value", local: "s32Value", snake: "s32_value"},
		{name: "reserved word", input: "default", exported: "Default", local: "defaultValue", snake: "default"},
		{name: "context parameter", input: "ctx", exported: "Ctx", local: "ctxValue", snake: "ctx"},
		{name: "empty", input: "", exported: "", local: "", snake: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
