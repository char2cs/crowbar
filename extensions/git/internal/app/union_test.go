package app_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func TestUnionMergesDisjointRoutesAndRefusesDuplicates(t *testing.T) {
	handler := func(
		guest.Call,
		string,
	) (guest.ActionResult, error) {
		return guest.ActionResult{}, nil
	}
	cases := []struct {
		name    string
		parts   []map[string]guest.ActionFunc
		want    []string
		wantErr string
	}{
		{"no parts", nil, nil, ""},
		{
			name:  "disjoint parts",
			parts: []map[string]guest.ActionFunc{{"git.a": handler}, {"git.b": handler}},
			want:  []string{"git.a", "git.b"},
		},
		{
			name:    "an id in two parts",
			parts:   []map[string]guest.ActionFunc{{"git.a": handler}, {"git.a": handler}},
			wantErr: "app: duplicate action \"git.a\"",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			merged, err := app.UnionActions("action", tc.parts...)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("err = %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected %v", err)
			}
			if got := slices.Sorted(maps.Keys(merged)); !slices.Equal(got, tc.want) {
				t.Fatalf("ids = %v, want %v", got, tc.want)
			}
		})
	}
}
