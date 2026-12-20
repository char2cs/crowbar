package reviewstore

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
	record "github.com/char2cs/crowbar/extensions/git/internal/review/record"
)

type ReviewReader interface {
	Get(key string) (entry record.Entry, found bool, err error)
	List(prefix string) (keys []string, err error)
}

func NewReviewReader(imports kv.Imports) ReviewReader {
	return importedReviewReader{store: kv.Client{Imports: imports}}
}
