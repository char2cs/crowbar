package session_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/session"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

type unionCase struct {
	name    string
	parts   []map[string]route.ActionFunc
	want    []string
	wantErr string
}

func idleAction(
	invocation.Call,
	string,
) (
	answer.ActionResult,
	error,
) {
	return answer.ActionResult{}, nil
}

func (tc unionCase) run(t *testing.T) {
	merged, err := session.Union("action", tc.parts...)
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
}

func TestUnionMergesDisjointRoutesAndRefusesDuplicates(t *testing.T) {
	cases := []unionCase{
		{name: "no parts"},
		{
			name:  "disjoint parts",
			parts: []map[string]route.ActionFunc{{"git.a": idleAction}, {"git.b": idleAction}},
			want:  []string{"git.a", "git.b"},
		},
		{
			name:    "an id in two parts",
			parts:   []map[string]route.ActionFunc{{"git.a": idleAction}, {"git.a": idleAction}},
			wantErr: "app: duplicate action \"git.a\"",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
