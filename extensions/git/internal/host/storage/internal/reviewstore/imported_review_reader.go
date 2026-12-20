package reviewstore

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/kv"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

type importedReviewReader struct {
	store kv.Client
}

func (r importedReviewReader) Get(key string) (
	entry review.Entry,
	found bool,
	err error,
) {
	current, found, err := r.store.Get(key)
	if err != nil || !found {
		return review.Entry{}, false, err
	}
	return review.Entry{Value: current.Value, Revision: current.Revision}, true, nil
}

func (r importedReviewReader) List(prefix string) (
	keys []string,
	err error,
) {
	return r.store.List(prefix)
}
