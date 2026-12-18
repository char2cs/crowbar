package diff_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/side"
)

func TestDiffActionServesTheUIPayloads(t *testing.T) {
	cases := []actionCase{
		{
			name: "files of the working tree", action: diff.ActionDiff,
			values: `{"workspace":"ws-1","view":"files"}`,
			want:   `"path":"a.txt","status":"modified","additions":1,"deletions":0`,
		},
		{
			name: "outline of the working tree", action: diff.ActionDiff,
			values: `{"workspace":"ws-1","view":"outline"}`,
			want:   `"hunks":[{"oldStart":1,"oldLines":1,"newStart":1,"newLines":2}]`,
		},
		{
			name: "patch with a line limit", action: diff.ActionDiff,
			values: `{"workspace":"ws-1","view":"patch","path":"a.txt","maxLines":500}`,
			want:   `"truncated":false`,
		},
		{
			name: "sides", action: diff.ActionDiff,
			values: `{"workspace":"ws-1","view":"sides","path":"a.ts","oldPath":"old.ts"}`,
			sides:  &fixedSides{},
			want:   `{"old":null,"new":null}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestDiffActionRefuses(t *testing.T) {
	cases := []actionCase{
		{name: "unknown view", action: diff.ActionDiff, values: `{"view":"blame"}`, kind: problem.KindInvalid},
		{name: "option as commit", action: diff.ActionDiff, values: `{"view":"files","commit":"--all"}`, kind: problem.KindInvalid},
		{
			name: "base cannot be resolved", action: diff.ActionDiff, values: `{"view":"files"}`, kind: problem.KindFailed,
			refs: func(string) fixedRefs { return fixedRefs{err: errBase} },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestSidesReceiveTheRenameAndTheResolvedRef(t *testing.T) {
	repo := fake.NewRepo(t)
	sides := &fixedSides{texts: side.Texts{}}
	routes := diff.New(diff.NewExecGit(repo)).Actions(fixedRefs{ref: "base"}, sides)
	_, err := routes[diff.ActionDiff](invocation.Call{CWD: repo.Dir()}, `{"view":"sides","path":"n.ts","oldPath":"o.ts"}`)
	if err != nil {
		t.Fatalf("sides: %v", err)
	}
	if want := [3]string{"base", "n.ts", "o.ts"}; sides.got != want {
		t.Fatalf("sides got %v, want %v", sides.got, want)
	}
}
