package gitlab_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/hosting/request"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

type lineCase struct {
	name string
	line int
	path string
	kind problem.ErrorKind
}

func (tc lineCase) run(t *testing.T) {
	exec := writable()
	remarks := []request.Remark{{Path: tc.path, Line: tc.line, Text: "r"}}
	_, err := forge(exec).PostReview(request.Review{Number: 4, Commit: "abc", Verdict: "comment", Remarks: remarks})
	if tc.kind == "" {
		requireNoError(t, err)
		return
	}
	requireKind(t, err, tc.kind)
	requireNothingWritten(t, exec)
}

func TestARemarkStandsOnlyOnALineOfThePatch(t *testing.T) {
	cases := []lineCase{
		{"an added line", 3, "a", ""},
		{"a line around it", 2, "a", ""},
		{"after a removed line", 11, "a", ""},
		{"between two hunks", 7, "a", problem.KindInvalid},
		{"past the end", 40, "a", problem.KindInvalid},
		{"a file that did not change", 1, "z", problem.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
