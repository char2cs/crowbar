package world

import (
	"strings"
	"testing"

	fakeevent "github.com/char2cs/crowbar/extensions/git/tests/fake/event"
)

type declaredCase struct {
	name    string
	event   string
	payload string
	refused string
}

func (tc declaredCase) run(t *testing.T) {
	err := checkDeclared([]fakeevent.Event{{Name: tc.event, Payload: tc.payload}})
	said := ""
	if err != nil {
		said = err.Error()
	}
	if (tc.refused == "") != (said == "") || !strings.Contains(said, tc.refused) {
		t.Fatalf("err = %q, want %q", said, tc.refused)
	}
}

func TestOnlyDeclaredEventsPass(t *testing.T) {
	cases := []declaredCase{
		{name: "declared", event: "git.review-changed", payload: `{"workspace":"o"}`},
		{name: "another field", event: "git.review-changed", payload: `{"workspace":"o","x":1}`, refused: `"x" is not declared`},
		{name: "field left out", event: "git.review-changed", payload: `{}`, refused: `["workspace"] are missing`},
		{name: "no schema", event: "git.unknown", payload: `{}`, refused: "no such file"},
		{name: "not JSON", event: "git.review-changed", payload: `{`, refused: "unexpected end"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
