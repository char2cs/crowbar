package fault_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/fault"
)

func TestInvalidErrorGivesItsReason(t *testing.T) {
	r := newRig(t)
	err := errOnly(r.service.Post(ownerOne, anchored("a.go", 0, 0, 0)))
	invalid := requireAs[fault.InvalidError](t, err)
	requireEqual(t, invalid.Reason, "incomplete anchor")
	requireContains(t, err, "review: incomplete anchor")
}

func anchored(
	file string,
	line int,
	start int,
	end int,
) discussion.PostInput {
	return discussion.PostInput{Comment: userComment("hi"), FilePath: file, LineNumber: line, StartLine: start, EndLine: end}
}
