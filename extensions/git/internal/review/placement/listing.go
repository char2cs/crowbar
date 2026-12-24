package placement

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/port"
)

type listing struct {
	threads Lister
	files   port.Files
	place   placer
}

func NewListing(
	threads Lister,
	files port.Files,
) Lister {
	return listing{threads: threads, files: files, place: Open}
}

func NewHistory(
	threads Lister,
	files port.Files,
) Lister {
	return listing{threads: threads, files: files, place: Threads}
}

func (l listing) List(owner string) (
	threads []discussion.Thread,
	err error,
) {
	threads, err = l.threads.List(owner)
	if err != nil {
		return nil, err
	}
	return l.place(l.files, threads), nil
}
