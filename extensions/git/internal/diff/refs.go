package diff

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const (
	parentSuffix = "^"
	rangeJoiner  = ".."
)

type Refs interface {
	Base(call guest.Call) (
		ref string,
		err error,
	)
}

func Resolve(
	refs Refs,
	call guest.Call,
	commit string,
) (
	ref string,
	err error,
) {
	if commit != "" {
		if err = checkRef(commit); err != nil {
			return "", err
		}
		return commit + parentSuffix + rangeJoiner + commit, nil
	}
	ref, err = refs.Base(call)
	if err != nil {
		return "", fmt.Errorf("diff: base ref: %w", err)
	}
	return ref, nil
}
