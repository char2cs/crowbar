package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func DecodeValues(raw string) (
	values Values,
	err error,
) {
	return decodeValues(raw)
}

func DecodeRetryState(raw string) (
	state RetryState,
	err error,
) {
	return decodeRetryState(raw)
}

func FolderResult(key string) (
	result guest.ActionResult,
	err error,
) {
	return folderResult(key)
}

func (s RetryState) Encode() (
	encoded string,
	err error,
) {
	return s.encode()
}
