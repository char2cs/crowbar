package reviewstore

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
	record "github.com/char2cs/crowbar/extensions/git/internal/review/record"
)

type importedReviewReader struct {
	store kv.Client
}

func (r importedReviewReader) Get(key string) (
	entry record.Entry,
	found bool,
	err error,
) {
	current, found, err := r.store.Get(key)
	if err != nil || !found {
		return record.Entry{}, false, err
	}
	return record.Entry{Value: current.Value, Revision: current.Revision}, true, nil
}

func (r importedReviewReader) List(prefix string) (
	keys []string,
	err error,
) {
	return r.store.List(prefix)
}

func NewReviewReader(imports kv.Imports) ReviewReader {
	return importedReviewReader{store: kv.Client{Imports: imports}}
}
