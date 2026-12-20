package retrystate_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/retrystate"
)

func TestDecode(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		folders []string
		failed  bool
	}{
		{name: "empty state", raw: ""},
		{name: "malformed state", raw: "{", failed: true},
		{name: "folders without a list", raw: `{"kind":"integrate"}`},
		{name: "valid state", raw: `{"kind":"integrate","folders":["a","b"]}`, folders: []string{"a", "b"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			folders, err := retrystate.Decode(tc.raw)
			if (err != nil) != tc.failed || !slices.Equal(folders, tc.folders) {
				t.Fatalf("Decode(%q) = %v, %v", tc.raw, folders, err)
			}
		})
	}
}

func TestEncodeRoundTrips(t *testing.T) {
	cases := []struct {
		name    string
		folders []string
	}{
		{name: "one folder", folders: []string{"a"}},
		{name: "two folders", folders: []string{"a", "b"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			encoded, err := retrystate.Encode(tc.folders)
			if err != nil {
				t.Fatalf("Encode: %v", err)
			}
			folders, err := retrystate.Decode(encoded)
			if err != nil || !slices.Equal(folders, tc.folders) {
				t.Fatalf("Decode(%q) = %v, %v", encoded, folders, err)
			}
		})
	}
}
