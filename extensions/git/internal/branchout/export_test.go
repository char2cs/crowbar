package branchout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
)

func DecodeCutValues(raw string) (
	branch string,
	err error,
) {
	values, err := decodeCutValues(raw)
	return values.Branch, err
}

func EncodeCutValues(branch string) (
	encoded string,
	err error,
) {
	return cutValues{Branch: branch}.encode()
}

func DecodeName(raw string) (
	name string,
	err error,
) {
	return decodeName(raw)
}

func NoteResult(note string) (
	result answer.ActionResult,
	err error,
) {
	return noteResult(note)
}
