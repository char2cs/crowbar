package guest_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func TestDecodeValues(t *testing.T) {
	type shape struct {
		Name string `json:"name"`
	}
	cases := []struct {
		name   string
		call   guest.Call
		values string
		want   shape
		kind   guest.ErrorKind
	}{
		{name: "decodes", call: guest.Call{CWD: "/r"}, values: `{"name":"x"}`, want: shape{Name: "x"}},
		{name: "blank values", call: guest.Call{CWD: "/r"}, values: "  "},
		{name: "no folder", values: `{}`, kind: guest.KindInvalid},
		{name: "malformed", call: guest.Call{CWD: "/r"}, values: `{`, kind: guest.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got shape
			err := guest.DecodeValues(tc.call, tc.values, &got)
			if tc.kind == "" {
				if err != nil || got != tc.want {
					t.Fatalf("got %+v, %v; want %+v", got, err, tc.want)
				}
				return
			}
			if guest.AsError(err).Kind != tc.kind {
				t.Fatalf("kind %v, want %v", guest.AsError(err).Kind, tc.kind)
			}
		})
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
