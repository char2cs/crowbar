package guest_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type decodeShape struct {
	Name string `json:"name"`
}

func TestDecodeValues(t *testing.T) {
	cases := []struct {
		name   string
		call   guest.Call
		values string
		want   decodeShape
		kind   guest.ErrorKind
	}{
		{name: "decodes", call: guest.Call{CWD: "/r"}, values: `{"name":"x"}`, want: decodeShape{Name: "x"}},
		{name: "blank values", call: guest.Call{CWD: "/r"}, values: "  "},
		{name: "no folder", values: `{}`, kind: guest.KindInvalid},
		{name: "malformed", call: guest.Call{CWD: "/r"}, values: `{`, kind: guest.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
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
	kind guest.ErrorKind,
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
	kind guest.ErrorKind,
) {
	t.Helper()
	if guest.AsError(err).Kind != kind {
		t.Fatalf("kind %v, want %v", guest.AsError(err).Kind, kind)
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
	if err := guest.RequireFolder(guest.Call{CWD: "/r"}); err != nil {
		t.Fatalf("unexpected %v", err)
	}
	if guest.AsError(guest.RequireFolder(guest.Call{})).Kind != guest.KindInvalid {
		t.Fatal("want invalid")
	}
}
