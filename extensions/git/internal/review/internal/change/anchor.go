package change

import (
	"cmp"

	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/fault"
)

const incompleteAnchor = "incomplete anchor"

type Anchor struct {
	Start int
	End   int
}

func AnchorOf(in discussion.PostInput) (
	found Anchor,
	err error,
) {
	if isGeneral(in) {
		return Anchor{}, nil
	}
	found = Anchor{
		Start: cmp.Or(in.StartLine, in.LineNumber),
		End:   cmp.Or(in.EndLine, in.LineNumber),
	}
	outOfRange := in.LineNumber < 0 || found.Start < 1
	badRange := outOfRange || found.End < found.Start
	missingFile := in.FilePath == ""
	if missingFile || badRange {
		return Anchor{}, fault.InvalidError{Reason: incompleteAnchor}
	}
	return found, nil
}

func isGeneral(in discussion.PostInput) bool {
	noLines := cmp.Or(in.LineNumber, in.StartLine, in.EndLine) == 0
	return in.FilePath == "" && noLines
}
