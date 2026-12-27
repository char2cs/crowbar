package arg

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

const (
	parentSuffix = "^"
	rangeJoiner  = ".."
	headRef      = "HEAD"
)

type Refs interface {
	Base(call invocation.Call) (
		ref string,
		err error,
	)
}

func Resolve(
	refs Refs,
	call invocation.Call,
	commit string,
) (
	ref string,
	err error,
) {
	if commit != "" {
		if err = CheckRef(commit); err != nil {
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

func (r Request) Ref(
	refs Refs,
	call invocation.Call,
) (
	ref string,
	err error,
) {
	if r.Uncommitted {
		return headRef, nil
	}
	return Resolve(refs, call, r.Commit)
}
