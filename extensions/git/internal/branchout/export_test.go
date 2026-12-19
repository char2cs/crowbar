package branchout

import (
	branchoutcutting "github.com/char2cs/crowbar/extensions/git/internal/branchout/cutting"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/rename"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
)

func DecodeCutValues(raw string) (
	branch string,
	err error,
) {
	values, err := branchoutcutting.DecodeCutValues(raw)
	return values.Branch, err
}

func EncodeCutValues(branch string) (
	encoded string,
	err error,
) {
	return branchoutcutting.CutValues{Branch: branch}.Encode()
}

func DecodeName(raw string) (
	name string,
	err error,
) {
	return rename.DecodeName(raw)
}

func NoteResult(note string) (
	result answer.ActionResult,
	err error,
) {
	return branchoutcutting.NoteResult(note)
}
