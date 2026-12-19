package storage

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

type ReviewReader struct {
	store client
}

func NewReviewReader(imports Imports) ReviewReader {
	return ReviewReader{store: client{imports: imports}}
}

func (r ReviewReader) Get(key string) (
	entry review.Entry,
	found bool,
	err error,
) {
	current, found, err := r.store.get(key)
	if err != nil || !found {
		return review.Entry{}, false, err
	}
	return review.Entry{Value: current.value, Revision: current.revision}, true, nil
}

func (r ReviewReader) List(prefix string) (
	keys []string,
	err error,
) {
	return r.store.list(prefix)
}
