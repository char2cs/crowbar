package review

import "cmp"

const incompleteAnchor = "incomplete anchor"

type anchor struct {
	start int
	end   int
}

func anchorOf(in PostInput) (
	found anchor,
	err error,
) {
	if isGeneral(in) {
		return anchor{}, nil
	}
	found = anchor{
		start: cmp.Or(in.StartLine, in.LineNumber),
		end:   cmp.Or(in.EndLine, in.LineNumber),
	}
	outOfRange := in.LineNumber < 0 || found.start < 1
	badRange := outOfRange || found.end < found.start
	missingFile := in.FilePath == ""
	if missingFile || badRange {
		return anchor{}, InvalidError{Reason: incompleteAnchor}
	}
	return found, nil
}

func isGeneral(in PostInput) bool {
	noLines := cmp.Or(in.LineNumber, in.StartLine, in.EndLine) == 0
	return in.FilePath == "" && noLines
}
