package placement

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/port"
)

type listing struct {
	threads Lister
	files   port.Files
}

func NewListing(
	threads Lister,
	files port.Files,
) Lister {
	return listing{threads: threads, files: files}
}

func (l listing) List(owner string) (
	threads []discussion.Thread,
	err error,
) {
	threads, err = l.threads.List(owner)
	if err != nil {
		return nil, err
	}
	return Threads(l.files, threads), nil
}
