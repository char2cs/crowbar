package guest_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

type decodeShape struct {
	Name string `json:"name"`
}

func TestDecodeValues(t *testing.T) {
	cases := []struct {
		Name   string
		call   invocation.Call
		values string
		want   decodeShape
		kind   problem.ErrorKind
	}{
		{Name: "decodes", call: invocation.Call{CWD: "/r"}, values: `{"name":"x"}`, want: decodeShape{Name: "x"}},
		{Name: "blank values", call: invocation.Call{CWD: "/r"}, values: "  "},
		{Name: "no folder", values: `{}`, kind: problem.KindInvalid},
		{Name: "malformed", call: invocation.Call{CWD: "/r"}, values: `{`, kind: problem.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			var got decodeShape
			err := guest.DecodeValues(tc.call, tc.values, &got)
			requireOutcome(t, got, err, tc.want, tc.kind)
		})
	}
}

func requireOutcome(
	t *testing.T,
	got decodeShape,
	err error,
	want decodeShape,
	kind problem.ErrorKind,
) {
	t.Helper()
	if kind != "" {
		requireKind(t, err, kind)
		return
	}
	requireDecoded(t, got, err, want)
}

func requireKind(
	t *testing.T,
	err error,
	kind problem.ErrorKind,
) {
	t.Helper()
	if problem.AsError(err).Kind != kind {
		t.Fatalf("kind %v, want %v", problem.AsError(err).Kind, kind)
	}
}

func requireDecoded(
	t *testing.T,
	got decodeShape,
	err error,
	want decodeShape,
) {
	t.Helper()
	if err != nil || got != want {
		t.Fatalf("got %+v, %v; want %+v", got, err, want)
	}
}

func TestRequireFolder(t *testing.T) {
	if err := guest.RequireFolder(invocation.Call{CWD: "/r"}); err != nil {
		t.Fatalf("unexpected %v", err)
	}
	if problem.AsError(guest.RequireFolder(invocation.Call{})).Kind != problem.KindInvalid {
		t.Fatal("want invalid")
	}
}
