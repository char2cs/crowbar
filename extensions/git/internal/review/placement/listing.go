package placement

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/port"
)

type listing struct {
	threads Store
	files   port.Files
}

func NewListing(
	threads Store,
	files port.Files,
) Lister {
	return listing{threads: threads, files: files}
}

func (l listing) List(
	owner string,
	withResolved bool,
) (
	threads []discussion.Thread,
	err error,
) {
	threads, err = l.threads.List(owner)
	if err != nil {
		return nil, err
	}
	if !withResolved {
		return Open(l.files, threads), nil
	}
	return Threads(l.files, threads), nil
}
