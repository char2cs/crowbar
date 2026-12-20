package reviewstore

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/kv"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

type ReviewReader interface {
	Get(key string) (entry review.Entry, found bool, err error)
	List(prefix string) (keys []string, err error)
}

func NewReviewReader(imports kv.Imports) ReviewReader {
	return importedReviewReader{store: kv.Client{Imports: imports}}
}
