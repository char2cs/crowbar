package change_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/fault"
)

type anchorCase struct {
	name      string
	in        discussion.PostInput
	wantStart int
	wantEnd   int
	wantErr   bool
}

func (c anchorCase) run(t *testing.T) {
	r := newRig(t)
	thread, err := r.service.Post(ownerOne, c.in)
	if c.wantErr {
		requireKind[fault.InvalidError](t, err)
		return
	}
	requireNoError(t, err)
	requireEqual(t, []int{thread.StartLine, thread.EndLine}, []int{c.wantStart, c.wantEnd})
	requireEqual(t, thread.LineNumber, c.in.LineNumber)
}

func anchored(
	file string,
	line int,
	start int,
	end int,
) discussion.PostInput {
	return discussion.PostInput{Comment: userComment("hi"), FilePath: file, LineNumber: line, StartLine: start, EndLine: end}
}

func TestPostAnchors(t *testing.T) {
	cases := []anchorCase{
		{name: "general comment", in: discussion.PostInput{Comment: userComment("hi")}},
		{name: "single line", in: anchored("a.go", 3, 0, 0), wantStart: 3, wantEnd: 3},
		{name: "explicit range", in: anchored("a.go", 5, 2, 5), wantStart: 2, wantEnd: 5},
		{name: "only the start given", in: anchored("a.go", 4, 2, 0), wantStart: 2, wantEnd: 4},
		{name: "range ending before it starts", in: anchored("a.go", 5, 6, 5), wantErr: true},
		{name: "line without a file", in: anchored("", 3, 0, 0), wantErr: true},
		{name: "range without a file", in: anchored("", 0, 1, 2), wantErr: true},
		{name: "file without lines", in: anchored("a.go", 0, 0, 0), wantErr: true},
		{name: "negative line", in: anchored("a.go", -1, 1, 1), wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func userComment(body string) discussion.Comment {
	return discussion.Comment{Author: "ana", Body: body}
}
